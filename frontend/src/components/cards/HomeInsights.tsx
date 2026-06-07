import Button from '@enact/sandstone/Button';

import css from '../../views/HomeView.module.css';
import type {DeviceEvent, HomeAd, HomeCard, Recommendation, Routine} from '../../types/home';

type Props = {
  ads: HomeAd[];
  cards: HomeCard[];
  deviceEvents: DeviceEvent[];
  onMarkEventRead: (eventId: string) => void;
  onRunRoutine: (routineId: string) => void;
  recommendations: Recommendation[];
  routines: Routine[];
};

export function HomeInsights({
  ads,
  cards,
  deviceEvents,
  onMarkEventRead,
  onRunRoutine,
  recommendations,
  routines
}: Props) {
  const visibleAds = ads.slice(0, 1);
  const visibleCards = cards.slice(0, 1);
  const visibleDeviceEvents = deviceEvents.slice(0, 1);
  const visibleRecommendations = recommendations.slice(0, 4);
  const visibleRoutines = routines.slice(0, 1);
  const heroRecommendation = visibleRecommendations[0];
  const heroAd = visibleAds[0];

  return (
    <section className={css.insightGrid}>
      <article className={css.heroPanel}>
        <div>
          <p className={css.sectionLabel}>{heroAd?.brand ?? 'LG Channels'}</p>
          <h2 className={css.heroTitle}>{heroRecommendation?.title ?? '오늘의 추천 콘텐츠'}</h2>
          <p className={css.heroCopy}>
            {heroRecommendation?.reason ?? heroAd?.title ?? '프로필에 맞춰 바로 이어볼 콘텐츠를 추천합니다.'}
          </p>
          <Button size="small">바로 보기</Button>
        </div>
        <div className={css.heroPosters} aria-hidden="true">
          {visibleRecommendations.slice(0, 3).map((item) => (
            <span key={item.id}>{item.title.slice(0, 2)}</span>
          ))}
        </div>
      </article>

      <nav aria-label="추천 카테고리" className={css.categoryRail}>
        <button type="button">Sports</button>
        <button type="button">Gaming</button>
        <button type="button">Music</button>
        <button type="button">Home Hub</button>
        <button type="button">Learning</button>
      </nav>

      <section className={css.previewRail}>
        <article className={css.previewCard}>
          <p className={css.sectionLabel}>Recent Input</p>
          <strong>{visibleCards[0]?.title ?? 'Why This Home'}</strong>
          <span>{visibleCards[0]?.reason ?? '프로필 기반으로 홈을 정리했습니다.'}</span>
        </article>
        <div className={css.cardList}>
          {deviceEvents.length === 0 ? <p className={css.emptyText}>새 알림이 없습니다.</p> : null}
          {visibleDeviceEvents.map((event) => (
            <article className={event.read ? css.eventCardRead : css.eventCard} key={event.id}>
              <strong>{event.message}</strong>
              <span>{event.severity}</span>
              <Button disabled={event.read} onClick={() => onMarkEventRead(event.id)} size="small">
                읽음
              </Button>
            </article>
          ))}
        </div>

        <div className={css.rail}>
          {visibleRoutines.map((routine) => (
            <article className={css.infoCard} key={routine.id}>
              <strong>{routine.name}</strong>
              <span>{routine.actions.length}개 기기 action</span>
              <Button onClick={() => onRunRoutine(routine.id)} size="small">
                실행
              </Button>
            </article>
          ))}
          {visibleRecommendations.slice(1, 3).map((item) => (
            <article className={css.railItem} key={item.id}>
              <strong>{item.title}</strong>
              <span>{item.reason}</span>
            </article>
          ))}
        </div>
        {visibleAds.map((ad) => (
          <aside className={css.adBanner} key={ad.id}>
            <span>{ad.brand}</span>
            <strong>{ad.title}</strong>
            <small>{ad.mockOnly ? 'mock slot' : ad.slot}</small>
          </aside>
        ))}
      </section>
    </section>
  );
}
