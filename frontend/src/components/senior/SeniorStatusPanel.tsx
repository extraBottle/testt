import Button from '@enact/sandstone/Button';

import css from '../../views/HomeView.module.css';
import type {GuardianNotification, SeniorCheckin} from '../../types/home';

type Props = {
  checkins: SeniorCheckin[];
  countdown: number | null;
  emergencyStatus: string | null;
  guardianNotification: GuardianNotification | null;
  onCancelEmergency: () => void;
  onCreateEmergency: () => void;
  onRespond: (checkinId: string) => void;
  profileMode: string;
};

export function SeniorStatusPanel({
  checkins,
  countdown,
  emergencyStatus,
  guardianNotification,
  onCancelEmergency,
  onCreateEmergency,
  onRespond,
  profileMode
}: Props) {
  if (profileMode !== 'senior' && checkins.length === 0 && !emergencyStatus) {
    return null;
  }

  return (
    <section aria-label="어르신 안심 상태" className={css.seniorPanel} data-testid="senior-care-panel">
      <div className={css.panelHeader}>
        <div>
          <p className={css.sectionLabel}>Senior Care</p>
          <h2 className={css.seniorTitle}>어르신 안심 모드</h2>
        </div>
        <Button data-testid="emergency-mock-button" onClick={() => onCreateEmergency()} size="small">
          119 mock
        </Button>
      </div>
      {checkins.map((checkin) => (
        <article className={css.checkinCard} key={checkin.id}>
          <h3>{checkin.reason}</h3>
          <p>{checkin.status}</p>
          <Button disabled={checkin.status === 'confirmed'} onClick={() => onRespond(checkin.id)} size="small">
            확인했어요
          </Button>
        </article>
      ))}
      {emergencyStatus ? (
        <article className={css.emergencyCard} data-testid="emergency-status-card">
          <strong>응급 이벤트: {emergencyStatus}</strong>
          {countdown !== null ? <span>{countdown}초 안에 취소할 수 있어요</span> : null}
          {emergencyStatus === 'pending' ? (
            <Button onClick={onCancelEmergency} size="small">
              취소
            </Button>
          ) : null}
        </article>
      ) : null}
      {guardianNotification ? (
        <article className={css.guardianCard} data-testid="guardian-notification-card">
          <strong>보호자 알림 mock 완료</strong>
          <span>{guardianNotification.message}</span>
          <span>{guardianNotification.target}</span>
        </article>
      ) : null}
    </section>
  );
}
