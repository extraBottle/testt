import Button from '@enact/sandstone/Button';

import {SeniorStatusPanel} from './SeniorStatusPanel';
import {AppWindowIcon, TvIcon} from '../icons/LineIcons';
import css from '../../views/HomeView.module.css';
import type {
  DeviceEvent,
  EmergencyEvent,
  GuardianNotification,
  HomeAd,
  HomeApp,
  HomeCard,
  Recommendation,
  Routine,
  SeniorCheckin
} from '../../types/home';

type Props = {
  ads: HomeAd[];
  apps: HomeApp[];
  cards: HomeCard[];
  checkins: SeniorCheckin[];
  countdown: number | null;
  deviceEvents: DeviceEvent[];
  emergencyStatus: EmergencyEvent['status'] | null;
  guardianNotification: GuardianNotification | null;
  onCancelEmergency: () => void;
  onCreateEmergency: () => void;
  onLaunchApp: (appId: string) => void;
  onMarkEventRead: (eventId: string) => void;
  onRespond: (checkinId: string) => void;
  onRunRoutine: (routineId: string) => void;
  recommendations: Recommendation[];
  routines: Routine[];
};

export function SeniorHomeDashboard({
  ads,
  apps,
  cards,
  checkins,
  countdown,
  deviceEvents,
  emergencyStatus,
  guardianNotification,
  onCancelEmergency,
  onCreateEmergency,
  onLaunchApp,
  onMarkEventRead,
  onRespond,
  onRunRoutine,
  recommendations,
  routines
}: Props) {
  const favoriteApps = apps.slice(0, 4);
  const visibleAlerts = deviceEvents.slice(0, 3);
  const featuredAd = ads[0];
  const featuredRecommendation = recommendations[0];
  const featuredRoutine = routines[0];
  const reasonCard = cards[0];

  return (
    <section aria-label="어르신 홈" className={css.seniorHomeGrid} data-testid="senior-home-grid">
      <article className={css.seniorHomeTile} data-testid="senior-alert-list">
        <div className={css.seniorTileHeader}>
          <p className={css.sectionLabel}>Alerts</p>
          <h2>알림 목록</h2>
        </div>
        <div className={css.seniorAlertList}>
          {checkins.map((checkin) => (
            <div className={css.seniorAlertItem} key={checkin.id}>
              <strong>{checkin.reason}</strong>
              <span>{checkin.status}</span>
              <Button disabled={checkin.status === 'confirmed'} onClick={() => onRespond(checkin.id)} size="small">
                확인
              </Button>
            </div>
          ))}
          {visibleAlerts.map((event) => (
            <div className={event.read ? css.seniorAlertRead : css.seniorAlertItem} key={event.id}>
              <strong>{event.message}</strong>
              <span>{event.severity}</span>
              <Button disabled={event.read} onClick={() => onMarkEventRead(event.id)} size="small">
                읽음
              </Button>
            </div>
          ))}
          {checkins.length === 0 && visibleAlerts.length === 0 ? <p className={css.emptyText}>새 알림이 없습니다.</p> : null}
        </div>
      </article>

      <article className={css.seniorHomeTile} data-testid="senior-favorite-apps">
        <div className={css.seniorTileHeader}>
          <p className={css.sectionLabel}>Favorites</p>
          <h2>주 사용 앱</h2>
        </div>
        <div className={css.seniorAppGrid}>
          {favoriteApps.map((app) => (
            <button className={css.seniorAppButton} key={app.id} onClick={() => onLaunchApp(app.id)} type="button">
              <span>
                {app.iconUrl ? <img alt="" src={app.iconUrl} /> : app.source === 'webos' ? <TvIcon /> : <AppWindowIcon />}
              </span>
              <strong>{app.name}</strong>
              <small>{app.category}</small>
            </button>
          ))}
        </div>
      </article>

      <article className={css.seniorHomeTile} data-testid="senior-ad-video">
        <div className={css.seniorTileHeader}>
          <p className={css.sectionLabel}>Video</p>
          <h2>광고 영상</h2>
        </div>
        <div className={css.seniorVideoFrame}>
          <span>재생</span>
          <strong>{featuredAd?.title ?? featuredRecommendation?.title ?? '오늘의 추천 영상'}</strong>
          <p>{featuredRecommendation?.reason ?? reasonCard?.reason ?? '관심사에 맞춘 짧은 영상을 추천합니다.'}</p>
        </div>
      </article>

      <article className={`${css.seniorHomeTile} ${css.seniorHomeCare}`} data-testid="senior-care-home-tile">
        <SeniorStatusPanel
          checkins={checkins}
          countdown={countdown}
          emergencyStatus={emergencyStatus}
          guardianNotification={guardianNotification}
          onCancelEmergency={onCancelEmergency}
          onCreateEmergency={onCreateEmergency}
          onRespond={onRespond}
          profileMode="senior"
        />
        {featuredRoutine ? (
          <Button onClick={() => onRunRoutine(featuredRoutine.id)} size="small">
            {featuredRoutine.name} 실행
          </Button>
        ) : null}
      </article>
    </section>
  );
}
