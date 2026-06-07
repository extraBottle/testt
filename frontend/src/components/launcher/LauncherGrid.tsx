import Button from '@enact/sandstone/Button';

import {AppWindowIcon, PinIcon, PinOffIcon, TvIcon} from '../icons/LineIcons';
import {useDirectionalSelection} from '../../hooks/useDirectionalSelection';
import css from '../../views/HomeView.module.css';
import type {HomeApp} from '../../types/home';

type Props = {
  apps: HomeApp[];
  editMode: boolean;
  onLaunchApp: (appId: string) => void;
  onMoveApp: (appId: string, direction: -1 | 1) => void;
  onToggleFavorite: (appId: string) => void;
  onToggleEditMode: () => void;
};

export function LauncherGrid({apps, editMode, onLaunchApp, onMoveApp, onToggleEditMode, onToggleFavorite}: Props) {
  const {selectedIndex, handleKeyDown} = useDirectionalSelection(apps.length);
  const installedCount = apps.filter((app) => app.source === 'webos').length;

  return (
    <section aria-label="앱 런처" className={css.panel} data-testid="launcher-grid" onKeyDown={handleKeyDown} tabIndex={0}>
      <div className={css.panelHeader}>
        <div>
          <p className={css.sectionLabel}>{installedCount > 0 ? 'Installed on this TV' : 'Launcher fallback'}</p>
          <h2 className={css.panelTitle}>앱 런처</h2>
        </div>
        <Button onClick={onToggleEditMode} selected={editMode} size="small">
          {editMode ? '고정 완료' : '즐겨찾기 편집'}
        </Button>
      </div>
      <div className={css.launcherGrid}>
        {apps.map((app, index) => (
          <article
            className={index === selectedIndex ? css.appTileSelected : css.appTile}
            data-testid={index === selectedIndex ? 'selected-app-tile' : 'app-tile'}
            key={app.id}
          >
            <button className={css.tileButton} data-testid={`launch-${app.id}`} onClick={() => onLaunchApp(app.id)} type="button">
              <span className={css.appIcon}>
                {app.iconUrl ? <img alt="" src={app.iconUrl} /> : app.source === 'webos' ? <TvIcon /> : <AppWindowIcon />}
              </span>
              <span className={css.appName}>{app.name}</span>
              <span className={css.appMeta}>{app.pinned ? 'Favorite' : app.category}</span>
            </button>
            {editMode ? (
              <div className={css.tileControls}>
                <button
                  aria-label={app.pinned ? `${app.name} 즐겨찾기 해제` : `${app.name} 즐겨찾기 고정`}
                  className={app.pinned ? css.pinButtonActive : css.pinButton}
                  onClick={() => onToggleFavorite(app.id)}
                  type="button"
                >
                  {app.pinned ? <PinOffIcon /> : <PinIcon />}
                </button>
                <Button disabled={index === 0} onClick={() => onMoveApp(app.id, -1)} size="small">
                  왼쪽
                </Button>
                <Button disabled={index === apps.length - 1} onClick={() => onMoveApp(app.id, 1)} size="small">
                  오른쪽
                </Button>
              </div>
            ) : null}
          </article>
        ))}
      </div>
    </section>
  );
}
