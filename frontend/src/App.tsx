import {useEffect, useState} from 'react';

import {HomeInsights} from './components/cards/HomeInsights';
import {LauncherGrid} from './components/launcher/LauncherGrid';
import {ProfileManager} from './components/profiles/ProfileManager';
import {SeniorHomeDashboard} from './components/senior/SeniorHomeDashboard';
import {SeniorStatusPanel} from './components/senior/SeniorStatusPanel';
import {VoiceCommandPanel} from './components/voice/VoiceCommandPanel';
import {HomeView} from './views/HomeView';
import css from './views/HomeView.module.css';
import {cacheProfileInWebOSDatabase} from './services/webosProfiles';
import {
  cancelEmergencyEvent,
  createProfile,
  createEmergencyEvent,
  fetchHome,
  fetchProfiles,
  launchApp,
  loginProfile,
  loginProfileByFace,
  markDeviceEventRead,
  parseVoiceCommand,
  prepareRealtimeSession,
  respondSeniorCheckin,
  runRoutine,
  sendGuardianNotification,
  updateProfile,
  updateAppOrder
} from './services/api';
import {fetchInstalledWebOSApps, launchWebOSApp, moveLauncherApp, setFavoriteApp} from './services/webosApps';
import type {
  EmergencyEvent,
  GuardianNotification,
  HomeApp,
  HomeData,
  Profile,
  ProfileFormPayload,
  RealtimeSession,
  RoutineRun,
  VoiceCommandResult
} from './types/home';

const defaultProfileId = 'profile-student';

export default function App() {
  const [countdown, setCountdown] = useState<number | null>(null);
  const [editMode, setEditMode] = useState(false);
  const [emergencyEvent, setEmergencyEvent] = useState<EmergencyEvent | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [guardianNotification, setGuardianNotification] = useState<GuardianNotification | null>(null);
  const [home, setHome] = useState<HomeData | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [launcherApps, setLauncherApps] = useState<HomeApp[]>([]);
  const [isRealtimeLoading, setIsRealtimeLoading] = useState(false);
  const [lastRoutineRun, setLastRoutineRun] = useState<RoutineRun | null>(null);
  const [profileManagerMode, setProfileManagerMode] = useState<'create' | 'edit' | 'unlock' | null>(null);
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [realtimeSession, setRealtimeSession] = useState<RealtimeSession | null>(null);
  const [selectedProfileId, setSelectedProfileId] = useState(defaultProfileId);
  const [targetProfileId, setTargetProfileId] = useState<string | null>(null);
  const [voiceResult, setVoiceResult] = useState<VoiceCommandResult | null>(null);

  useEffect(() => {
    fetchProfiles()
      .then((data) => setProfiles(data.profiles))
      .catch(() => {
        setProfiles([
          {id: 'profile-student', mode: 'student', name: '학생', preferenceTags: [], hasFace: false},
          {id: 'profile-guest', mode: 'guest', name: '손님', preferenceTags: [], hasFace: false},
          {id: 'profile-senior', mode: 'senior', name: '어르신', preferenceTags: [], hasFace: false}
        ]);
      });
  }, []);

  useEffect(() => {
    refreshHome(selectedProfileId);
  }, [selectedProfileId]);

  useEffect(() => {
    fetchInstalledWebOSApps(home?.apps ?? [])
      .then((apps) => setLauncherApps(apps))
      .catch(() => setLauncherApps(home?.apps ?? []));
  }, [home?.apps]);

  useEffect(() => {
    if (!emergencyEvent || emergencyEvent.status !== 'pending') {
      setCountdown(null);
      return undefined;
    }

    setCountdown(emergencyEvent.countdownSec);
    const timer = window.setInterval(() => {
      setCountdown((current) => {
        if (current === null || current <= 0) {
          window.clearInterval(timer);
          return 0;
        }
        return current - 1;
      });
    }, 1000);

    return () => window.clearInterval(timer);
  }, [emergencyEvent]);

  useEffect(() => {
    if (!emergencyEvent || emergencyEvent.status !== 'pending' || countdown !== 0 || guardianNotification) {
      return;
    }

    sendGuardianNotification(
      selectedProfileId,
      emergencyEvent.id,
      '응급 확인 카운트다운이 만료되어 보호자 알림 mock을 보냈습니다.'
    )
      .then((notification) => {
        setGuardianNotification(notification);
        setEmergencyEvent((current) => (current ? {...current, status: notification.status} : current));
        setErrorMessage(null);
      })
      .catch((error) => {
        setErrorMessage(error instanceof Error ? error.message : '보호자 알림 mock을 보내지 못했습니다.');
      });
  }, [countdown, emergencyEvent, guardianNotification, selectedProfileId]);

  async function refreshHome(profileId = selectedProfileId) {
    setIsLoading(true);
    try {
      const nextHome = await fetchHome(profileId);
      setHome(nextHome);
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '홈 데이터를 불러오지 못했습니다.');
    } finally {
      setIsLoading(false);
    }
  }

  async function refreshProfiles() {
    const data = await fetchProfiles();
    setProfiles(data.profiles);
    return data.profiles;
  }

  function handleSelectProfile(profileId: string) {
    if (profileId === selectedProfileId) {
      return;
    }
    setTargetProfileId(profileId);
    setProfileManagerMode('unlock');
  }

  function handleCreateProfile() {
    setTargetProfileId(null);
    setProfileManagerMode('create');
  }

  function handleEditProfile() {
    setTargetProfileId(selectedProfileId);
    setProfileManagerMode('edit');
  }

  async function handleUnlockProfile(profileId: string, pin: string) {
    try {
      const login = await loginProfile(profileId, pin);
      setSelectedProfileId(login.profile.id);
      setProfileManagerMode(null);
      setTargetProfileId(null);
      setErrorMessage(null);
      await refreshProfiles();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '프로필 인증에 실패했습니다.');
    }
  }

  async function handleFaceLogin(faceDescriptor: string) {
    try {
      const login = await loginProfileByFace(faceDescriptor);
      setSelectedProfileId(login.profile.id);
      setProfileManagerMode(null);
      setTargetProfileId(null);
      setErrorMessage(null);
      await refreshProfiles();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '얼굴 인식 로그인에 실패했습니다.');
    }
  }

  async function handleSaveProfile(profileId: string | null, payload: ProfileFormPayload) {
    try {
      const profile = profileId ? await updateProfile(profileId, payload) : await createProfile(payload);
      await cacheProfileInWebOSDatabase(profile.id, payload);
      await refreshProfiles();
      setSelectedProfileId(profile.id);
      setProfileManagerMode(null);
      setTargetProfileId(null);
      setErrorMessage(null);
      return profile;
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '프로필을 저장하지 못했습니다.');
      throw error;
    }
  }

  async function handleMoveApp(appId: string, direction: -1 | 1) {
    if (launcherApps.some((app) => app.source === 'webos')) {
      setLauncherApps((current) => moveLauncherApp(current, appId, direction));
      return;
    }

    if (!home) {
      return;
    }

    const currentIndex = home.apps.findIndex((app) => app.id === appId);
    const targetIndex = currentIndex + direction;
    if (currentIndex < 0 || targetIndex < 0 || targetIndex >= home.apps.length) {
      return;
    }

    const nextApps = [...home.apps];
    [nextApps[currentIndex], nextApps[targetIndex]] = [nextApps[targetIndex], nextApps[currentIndex]];
    setHome({...home, apps: nextApps});

    try {
      const updatedApps = await updateAppOrder(
        selectedProfileId,
        nextApps.map((app) => app.id)
      );
      setHome((current) => (current ? {...current, apps: updatedApps} : current));
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '앱 순서를 저장하지 못했습니다.');
    }
  }

  async function handleLaunchApp(appId: string) {
    const launcherApp = launcherApps.find((app) => app.id === appId);
    try {
      const launchedOnTV = launcherApp ? await launchWebOSApp(launcherApp) : false;
      if (!launchedOnTV) {
        await launchApp(selectedProfileId, appId);
      }
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '앱 실행 이벤트를 기록하지 못했습니다.');
    }
  }

  function handleToggleFavorite(appId: string) {
    setLauncherApps((current) => {
      const app = current.find((item) => item.id === appId);
      return app ? setFavoriteApp(current, appId, !app.pinned) : current;
    });
  }

  async function handleMarkEventRead(eventId: string) {
    try {
      const updatedEvent = await markDeviceEventRead(eventId);
      setHome((current) =>
        current
          ? {
              ...current,
              deviceEvents: current.deviceEvents.map((event) => (event.id === updatedEvent.id ? updatedEvent : event))
            }
          : current
      );
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '알림 상태를 변경하지 못했습니다.');
    }
  }

  async function handleRunRoutine(routineId: string) {
    try {
      const run = await runRoutine(selectedProfileId, routineId);
      setLastRoutineRun(run);
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '루틴을 실행하지 못했습니다.');
    }
  }

  async function handleVoiceSubmit(transcript: string) {
    try {
      const result = await parseVoiceCommand(selectedProfileId, transcript);
      setVoiceResult(result);
      setErrorMessage(null);
      if (result.intent === 'run_routine' && result.slots.routineId) {
        await handleRunRoutine(result.slots.routineId);
      }
      if (result.intent === 'switch_profile' && result.slots.profileId) {
        handleSelectProfile(result.slots.profileId);
      }
      if (result.intent === 'emergency_request') {
        await handleCreateEmergency(transcript);
      }
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '음성 명령을 처리하지 못했습니다.');
    }
  }

  async function handlePrepareRealtime() {
    setIsRealtimeLoading(true);
    try {
      const session = await prepareRealtimeSession(selectedProfileId, 'push_to_talk');
      setRealtimeSession(session);
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Realtime fallback을 준비하지 못했습니다.');
    } finally {
      setIsRealtimeLoading(false);
    }
  }

  async function handleRespondCheckin(checkinId: string) {
    try {
      const updatedCheckin = await respondSeniorCheckin(selectedProfileId, checkinId, 'confirmed');
      setHome((current) =>
        current
          ? {
              ...current,
              seniorCheckins: current.seniorCheckins.map((checkin) =>
                checkin.id === updatedCheckin.id ? updatedCheckin : checkin
              )
            }
          : current
      );
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '안부 확인 상태를 변경하지 못했습니다.');
    }
  }

  async function handleCreateEmergency(phrase = '119 불러줘') {
    try {
      const event = await createEmergencyEvent(selectedProfileId, phrase);
      setEmergencyEvent(event);
      setGuardianNotification(null);
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '응급 이벤트를 만들지 못했습니다.');
    }
  }

  async function handleCancelEmergency() {
    if (!emergencyEvent) {
      return;
    }

    try {
      const event = await cancelEmergencyEvent(emergencyEvent.id);
      setEmergencyEvent(event);
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : '응급 이벤트를 취소하지 못했습니다.');
    }
  }

  const showCarePanel = home?.profile.mode === 'senior' || emergencyEvent !== null || guardianNotification !== null;
  const showSeniorHome = home?.profile.mode === 'senior';
  const targetProfile = profiles.find((profile) => profile.id === targetProfileId) ?? null;

  return (
    <HomeView
      errorMessage={errorMessage}
      home={home}
      isLoading={isLoading}
      onCreateProfile={handleCreateProfile}
      onEditProfile={handleEditProfile}
      onRefresh={() => refreshHome()}
      onSelectProfile={handleSelectProfile}
      profiles={profiles}
      selectedProfileId={selectedProfileId}
    >
      <ProfileManager
        activeProfileId={selectedProfileId}
        isOpen={profileManagerMode !== null}
        mode={profileManagerMode ?? 'unlock'}
        onClose={() => setProfileManagerMode(null)}
        onFaceLogin={handleFaceLogin}
        onSaveProfile={handleSaveProfile}
        onUnlock={handleUnlockProfile}
        profiles={profiles}
        targetProfile={profileManagerMode === 'edit' ? profiles.find((profile) => profile.id === selectedProfileId) ?? null : targetProfile}
      />
      {showSeniorHome ? (
        <SeniorHomeDashboard
          ads={home?.ads ?? []}
          apps={launcherApps.length > 0 ? launcherApps : home?.apps ?? []}
          cards={home?.cards ?? []}
          checkins={home?.seniorCheckins ?? []}
          countdown={countdown}
          deviceEvents={home?.deviceEvents ?? []}
          emergencyStatus={emergencyEvent?.status ?? null}
          guardianNotification={guardianNotification}
          onCancelEmergency={handleCancelEmergency}
          onCreateEmergency={handleCreateEmergency}
          onLaunchApp={handleLaunchApp}
          onMarkEventRead={handleMarkEventRead}
          onRespond={handleRespondCheckin}
          onRunRoutine={handleRunRoutine}
          recommendations={home?.recommendations ?? []}
          routines={home?.routines ?? []}
        />
      ) : (
        <>
          <div className={css.launcherColumn}>
            <LauncherGrid
              apps={launcherApps.length > 0 ? launcherApps : home?.apps ?? []}
              editMode={editMode}
              onLaunchApp={handleLaunchApp}
              onMoveApp={handleMoveApp}
              onToggleFavorite={handleToggleFavorite}
              onToggleEditMode={() => setEditMode((current) => !current)}
            />
          </div>
          <div className={css.controlColumn}>
            {showCarePanel ? (
              <SeniorStatusPanel
                checkins={home?.seniorCheckins ?? []}
                countdown={countdown}
                emergencyStatus={emergencyEvent?.status ?? null}
                guardianNotification={guardianNotification}
                onCancelEmergency={handleCancelEmergency}
                onCreateEmergency={handleCreateEmergency}
                onRespond={handleRespondCheckin}
                profileMode={home?.profile.mode ?? ''}
              />
            ) : (
              <VoiceCommandPanel
                isRealtimeLoading={isRealtimeLoading}
                lastRoutineRun={lastRoutineRun}
                onPrepareRealtime={handlePrepareRealtime}
                onSubmit={handleVoiceSubmit}
                realtimeSession={realtimeSession}
                result={voiceResult}
              />
            )}
          </div>
          <HomeInsights
            ads={home?.ads ?? []}
            cards={home?.cards ?? []}
            deviceEvents={home?.deviceEvents ?? []}
            onMarkEventRead={handleMarkEventRead}
            onRunRoutine={handleRunRoutine}
            recommendations={home?.recommendations ?? []}
            routines={home?.routines ?? []}
          />
        </>
      )}
    </HomeView>
  );
}
