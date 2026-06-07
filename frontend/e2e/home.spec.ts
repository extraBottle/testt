import {expect, test} from '@playwright/test';

test.beforeEach(async ({page}) => {
  await page.addInitScript(() => {
    window.localStorage.setItem('homeHubApiBaseUrl', 'http://127.0.0.1:18080/api/v1');
  });
});

test('demo flow switches profile, runs voice routine, reads alert, and sends guardian mock', async ({page}) => {
  await page.goto('/');

  await expect(page.getByTestId('home-screen')).toContainText('학생');
  await expect(page.getByTestId('selected-app-tile')).toContainText('Live TV');

  await page.getByTestId('launcher-grid').focus();
  await page.keyboard.press('ArrowRight');
  await expect(page.getByTestId('selected-app-tile')).toContainText('YouTube');

  await page.getByTestId('voice-transcript-input').fill('영화 모드 실행');
  await page.getByTestId('voice-command-panel').getByRole('button', {exact: true, name: '실행'}).click();
  await expect(page.getByTestId('voice-result')).toContainText('run_routine');
  await expect(page.getByText('루틴 실행 완료')).toBeVisible();

  await page.getByRole('button', {name: 'Realtime 준비'}).click();
  await expect(page.getByTestId('realtime-status')).toContainText('local_intent');

  await page.getByRole('button', {name: '읽음'}).first().click();
  await expect(page.getByText('공기질이 나쁩니다. 공기청정기 강풍 모드를 추천합니다.')).toBeVisible();

  await page.getByTestId('profile-profile-senior').click();
  await page.getByLabel('4자리 프로필 비밀번호').fill('0000');
  await page.getByRole('button', {name: 'PIN 로그인'}).click();
  await expect(page.getByTestId('senior-care-panel')).toContainText('어르신 안심 모드');

  await page.getByTestId('emergency-mock-button').click();
  await expect(page.getByTestId('emergency-status-card')).toContainText('pending');
  await expect(page.getByTestId('guardian-notification-card')).toContainText('보호자 알림 mock 완료', {
    timeout: 20_000
  });
});

test('profile manager creates a PIN-protected demo profile', async ({page}) => {
  await page.goto('/');

  await page.getByRole('button', {name: '프로필 추가'}).click();
  await expect(page.getByRole('dialog')).toContainText('프로필 추가');
  await page.getByLabel('이름').fill('발표 게스트');
  await page.getByLabel('역할').selectOption('guest');
  await page.getByLabel('4자리 비밀번호').fill('1234');
  await page.getByRole('button', {name: '저장'}).click();

  await expect(page.getByTestId('home-screen')).toContainText('발표 게스트');
  await page.getByTestId('profile-profile-student').click();
  await expect(page.getByRole('dialog')).toContainText('프로필 잠금 해제');
  await page.getByLabel('4자리 프로필 비밀번호').fill('0000');
  await page.getByRole('button', {name: 'PIN 로그인'}).click();
  await expect(page.getByTestId('home-screen')).toContainText('학생');
});
