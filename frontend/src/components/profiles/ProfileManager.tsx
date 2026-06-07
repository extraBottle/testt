import Button from '@enact/sandstone/Button';
import type {MutableRefObject} from 'react';
import {useEffect, useRef, useState} from 'react';

import css from '../../views/HomeView.module.css';
import type {Profile, ProfileFormPayload} from '../../types/home';
import {probeWebOSCamera} from '../../services/webosProfiles';

type Props = {
  activeProfileId: string;
  isOpen: boolean;
  mode: 'create' | 'edit' | 'unlock';
  onClose: () => void;
  onFaceLogin: (faceDescriptor: string) => Promise<void>;
  onSaveProfile: (profileId: string | null, payload: ProfileFormPayload) => Promise<Profile>;
  onUnlock: (profileId: string, pin: string) => Promise<void>;
  profiles: Profile[];
  targetProfile: Profile | null;
};

const profileModes = [
  {value: 'student', label: '학생'},
  {value: 'parent', label: '부모'},
  {value: 'senior', label: '어르신'},
  {value: 'guest', label: '게스트'}
];

export function ProfileManager({
  activeProfileId,
  isOpen,
  mode,
  onClose,
  onFaceLogin,
  onSaveProfile,
  onUnlock,
  profiles,
  targetProfile
}: Props) {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const [cameraError, setCameraError] = useState<string | null>(null);
  const [capturedImage, setCapturedImage] = useState('');
  const [faceDescriptor, setFaceDescriptor] = useState('');
  const [formMode, setFormMode] = useState('student');
  const [name, setName] = useState('');
  const [pin, setPin] = useState('');
  const [status, setStatus] = useState<string | null>(null);
  const isEditor = mode === 'create' || mode === 'edit';

  useEffect(() => {
    if (!isOpen || !isEditor) {
      return;
    }
    setName(mode === 'edit' ? targetProfile?.name ?? '' : '');
    setFormMode(mode === 'edit' ? targetProfile?.mode ?? 'student' : 'student');
    setPin('');
    setCapturedImage('');
    setFaceDescriptor('');
    setStatus(null);
  }, [isEditor, isOpen, mode, targetProfile]);

  useEffect(() => {
    if (!isOpen) {
      stopCamera();
    }
    return stopCamera;
  }, [isOpen]);

  if (!isOpen) {
    return null;
  }

  async function startCamera() {
    setCameraError(null);
    const cameraProbe = await probeWebOSCamera();
    if (cameraProbe.covered) {
      setCameraError('TV 내장 카메라 커버가 닫혀 있습니다.');
      return;
    }
    setStatus(
      cameraProbe.source === 'webos-camera'
        ? 'webOS Camera Service로 카메라 장치를 확인했습니다.'
        : 'webOS Camera Service가 없어 브라우저 카메라 fallback을 사용합니다.'
    );
    try {
      const stream = await navigator.mediaDevices.getUserMedia({video: {facingMode: 'user'}, audio: false});
      streamRef.current = stream;
      if (videoRef.current) {
        videoRef.current.srcObject = stream;
        await videoRef.current.play();
      }
    } catch {
      setCameraError(cameraProbe.available ? 'TV 카메라 권한을 확인해주세요.' : '연결된 카메라를 찾지 못했습니다.');
    }
  }

  function stopCamera() {
    streamRef.current?.getTracks().forEach((track) => track.stop());
    streamRef.current = null;
  }

  function captureFace() {
    const video = videoRef.current;
    if (!video || video.videoWidth === 0 || video.videoHeight === 0) {
      setCameraError('카메라 화면이 준비된 뒤 다시 캡처해주세요.');
      return;
    }
    const canvas = document.createElement('canvas');
    canvas.width = 160;
    canvas.height = 160;
    const context = canvas.getContext('2d');
    if (!context) {
      setCameraError('얼굴 캡처를 처리하지 못했습니다.');
      return;
    }
    context.drawImage(video, 0, 0, canvas.width, canvas.height);
    const image = canvas.toDataURL('image/jpeg', 0.74);
    const descriptor = createFaceDescriptor(context.getImageData(0, 0, canvas.width, canvas.height));
    setCapturedImage(image);
    setFaceDescriptor(descriptor);
    setStatus('얼굴 등록 샘플을 캡처했습니다.');
  }

  async function saveProfile() {
    if (!/^\d{4}$/.test(pin)) {
      setStatus('4자리 숫자 비밀번호를 입력해주세요.');
      return;
    }
    const payload: ProfileFormPayload = {
      name,
      mode: formMode,
      pin,
      preferenceTags: [formMode],
      faceDescriptor,
      faceImage: capturedImage
    };
    await onSaveProfile(mode === 'edit' ? targetProfile?.id ?? null : null, payload);
  }

  async function unlockWithFace() {
    setStatus('카메라 얼굴 인식 중입니다.');
    if (!faceDescriptor) {
      captureFace();
      return;
    }
    await onFaceLogin(faceDescriptor);
  }

  async function unlockWithPin() {
    if (!targetProfile) {
      return;
    }
    await onUnlock(targetProfile.id, pin);
  }

  const title = mode === 'create' ? '프로필 추가' : mode === 'edit' ? '프로필 변경' : '프로필 잠금 해제';

  return (
    <section aria-modal="true" className={css.profileModal} role="dialog">
      <div className={css.profileDialog}>
        <div className={css.profileDialogHeader}>
          <div>
            <p className={css.sectionLabel}>Profiles</p>
            <h2>{title}</h2>
          </div>
          <Button onClick={onClose} size="small">
            닫기
          </Button>
        </div>

        {mode === 'unlock' ? (
          <div className={css.profileUnlockGrid}>
            <div className={css.profileList}>
              {profiles.map((profile) => (
                <div className={profile.id === targetProfile?.id ? css.profileChoiceActive : css.profileChoice} key={profile.id}>
                  <strong>{profile.name}</strong>
                  <span>{modeLabel(profile.mode)} · {profile.hasFace ? '얼굴 등록됨' : 'PIN 전용'}</span>
                </div>
              ))}
            </div>
            <div className={css.profileForm}>
              <p className={css.profileHint}>
                {targetProfile?.name ?? '프로필'}로 전환하려면 4자리 비밀번호를 입력하거나 등록된 얼굴을 인식하세요.
              </p>
              <input
                aria-label="4자리 프로필 비밀번호"
                inputMode="numeric"
                maxLength={4}
                onChange={(event) => setPin(event.target.value.replace(/\D/g, '').slice(0, 4))}
                placeholder="0000"
                type="password"
                value={pin}
              />
              <div className={css.profileActions}>
                <Button disabled={pin.length !== 4} onClick={unlockWithPin} size="small">
                  PIN 로그인
                </Button>
                <Button onClick={startCamera} size="small">
                  카메라 켜기
                </Button>
                <Button onClick={captureFace} size="small">
                  얼굴 캡처
                </Button>
                <Button disabled={!faceDescriptor} onClick={unlockWithFace} size="small">
                  얼굴 로그인
                </Button>
              </div>
              <CameraPreview capturedImage={capturedImage} videoRef={videoRef} />
            </div>
          </div>
        ) : (
          <div className={css.profileEditorGrid}>
            <div className={css.profileForm}>
              <label>
                이름
                <input onChange={(event) => setName(event.target.value)} placeholder="프로필 이름" value={name} />
              </label>
              <label>
                역할
                <select onChange={(event) => setFormMode(event.target.value)} value={formMode}>
                  {profileModes.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                4자리 비밀번호
                <input
                  inputMode="numeric"
                  maxLength={4}
                  onChange={(event) => setPin(event.target.value.replace(/\D/g, '').slice(0, 4))}
                  placeholder={mode === 'edit' ? '새 PIN 입력' : '0000'}
                  type="password"
                  value={pin}
                />
              </label>
              <div className={css.profileActions}>
                <Button onClick={startCamera} size="small">
                  카메라 켜기
                </Button>
                <Button onClick={captureFace} size="small">
                  얼굴 등록
                </Button>
                <Button disabled={name.trim() === '' || pin.length !== 4} onClick={saveProfile} size="small">
                  저장
                </Button>
              </div>
            </div>
            <CameraPreview capturedImage={capturedImage} videoRef={videoRef} />
          </div>
        )}

        {cameraError || status ? <p className={css.profileStatus}>{cameraError ?? status}</p> : null}
        {activeProfileId ? <span className={css.profileActiveNote}>현재 프로필: {activeProfileId}</span> : null}
      </div>
    </section>
  );
}

function CameraPreview({
  capturedImage,
  videoRef
}: {
  capturedImage: string;
  videoRef: MutableRefObject<HTMLVideoElement | null>;
}) {
  return (
    <div className={css.cameraPanel}>
      <video muted playsInline ref={videoRef} />
      {capturedImage ? <img alt="등록된 얼굴 캡처" src={capturedImage} /> : null}
    </div>
  );
}

function createFaceDescriptor(image: ImageData): string {
  const width = image.width;
  const height = image.height;
  const cells = 8;
  const values: number[] = [];
  for (let y = 0; y < cells; y += 1) {
    for (let x = 0; x < cells; x += 1) {
      let total = 0;
      let count = 0;
      const startX = Math.floor((x * width) / cells);
      const endX = Math.floor(((x + 1) * width) / cells);
      const startY = Math.floor((y * height) / cells);
      const endY = Math.floor(((y + 1) * height) / cells);
      for (let py = startY; py < endY; py += 1) {
        for (let px = startX; px < endX; px += 1) {
          const offset = (py * width + px) * 4;
          total += image.data[offset] * 0.299 + image.data[offset + 1] * 0.587 + image.data[offset + 2] * 0.114;
          count += 1;
        }
      }
      values.push(total / Math.max(count, 1));
    }
  }
  const average = values.reduce((sum, value) => sum + value, 0) / values.length;
  return values.map((value) => (value >= average ? '1' : '0')).join('');
}

function modeLabel(mode: string) {
  return profileModes.find((option) => option.value === mode)?.label ?? mode;
}
