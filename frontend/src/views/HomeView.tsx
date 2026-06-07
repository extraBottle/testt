import Button from '@enact/sandstone/Button';
import ThemeDecorator from '@enact/sandstone/ThemeDecorator';
import type {ReactNode} from 'react';

import {GridIcon, HomeIcon, SearchIcon, SettingsIcon, UserIcon} from '../components/icons/LineIcons';
import css from './HomeView.module.css';
import type {HomeData, Profile} from '../types/home';

type Props = {
  children: ReactNode;
  errorMessage: string | null;
  home: HomeData | null;
  isLoading: boolean;
  onRefresh: () => void;
  onCreateProfile: () => void;
  onEditProfile: () => void;
  onSelectProfile: (profileId: string) => void;
  profiles: Profile[];
  selectedProfileId: string;
};

function HomeViewBase({
  children,
  errorMessage,
  home,
  isLoading,
  onCreateProfile,
  onEditProfile,
  onRefresh,
  onSelectProfile,
  profiles,
  selectedProfileId
}: Props) {
  return (
    <main className={css.screen} data-testid="home-screen">
      <span aria-hidden="true" className={css.lMotif} />
      <span aria-hidden="true" className={css.gMotif} />
      <section className={css.header}>
        <div>
          <p className={css.eyebrow}>LG ThinQ Home Hub</p>
          <h1 className={css.title}>{home?.profile.name ?? '홈을 불러오는 중'}</h1>
          <p className={css.subtitle}>Context-aware webOS care experience</p>
        </div>
        <div className={css.headerActions}>
          {profiles.map((profile) => (
            <Button
              data-testid={`profile-${profile.id}`}
              key={profile.id}
              onClick={() => onSelectProfile(profile.id)}
              selected={profile.id === selectedProfileId}
              size="small"
            >
              {profile.name}
            </Button>
          ))}
          <Button onClick={onCreateProfile} size="small">
            프로필 추가
          </Button>
          <Button disabled={!selectedProfileId} onClick={onEditProfile} size="small">
            프로필 변경
          </Button>
          <Button disabled={isLoading} onClick={onRefresh} size="small">
            새로고침
          </Button>
        </div>
      </section>
      {errorMessage ? (
        <section aria-live="polite" className={css.errorBanner}>
          <strong>네트워크 fallback</strong>
          <span>{errorMessage}</span>
          <Button onClick={onRefresh} size="small">
            다시 연결
          </Button>
        </section>
      ) : null}
      <section className={css.content}>
        <nav aria-label="webOS quick rail" className={css.sideRail}>
          <span aria-hidden="true"><UserIcon /></span>
          <span aria-hidden="true"><HomeIcon /></span>
          <span aria-hidden="true"><SettingsIcon /></span>
          <span aria-hidden="true"><SearchIcon /></span>
          <span aria-hidden="true"><GridIcon /></span>
        </nav>
        {children}
      </section>
    </main>
  );
}

export const HomeView = ThemeDecorator(HomeViewBase);
