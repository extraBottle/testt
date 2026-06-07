import Button from '@enact/sandstone/Button';
import {useState} from 'react';

import css from '../../views/HomeView.module.css';
import type {RealtimeSession, RoutineRun, VoiceCommandResult} from '../../types/home';

type Props = {
  isRealtimeLoading: boolean;
  lastRoutineRun: RoutineRun | null;
  realtimeSession: RealtimeSession | null;
  result: VoiceCommandResult | null;
  onPrepareRealtime: () => void;
  onSubmit: (transcript: string) => void;
};

const quickCommands = ['영화 모드 실행', '손님 모드로 바꿔줘', '119 불러줘'];

function formatRealtimeMode(mode?: string) {
  if (!mode) {
    return 'local';
  }

  return mode === 'local_intent' ? 'local' : mode.replace('_', ' ');
}

export function VoiceCommandPanel({
  isRealtimeLoading,
  lastRoutineRun,
  onPrepareRealtime,
  onSubmit,
  realtimeSession,
  result
}: Props) {
  const [transcript, setTranscript] = useState('영화 모드 실행');

  return (
    <section aria-label="음성 명령" className={css.panel} data-testid="voice-command-panel">
      <div className={css.panelHeader}>
        <div>
          <p className={css.sectionLabel}>Voice</p>
          <h2 className={css.panelTitle}>Push-to-Talk</h2>
        </div>
        <Button onClick={() => onSubmit(transcript)} size="small">
          실행
        </Button>
      </div>
      <div className={css.realtimeBar}>
        <div>
          <span className={css.realtimeLabel}>Fallback</span>
          <strong>{formatRealtimeMode(realtimeSession?.mode)}</strong>
        </div>
        <Button disabled={isRealtimeLoading} onClick={onPrepareRealtime} size="small">
          {isRealtimeLoading ? '준비 중' : 'Realtime 준비'}
        </Button>
      </div>
      {realtimeSession ? (
        <article className={realtimeSession.enabled ? css.realtimeReady : css.realtimeFallback} data-testid="realtime-status">
          <strong>{realtimeSession.enabled ? 'OpenAI Realtime ready' : '로컬 intent 유지'}</strong>
          <span>{realtimeSession.mode}</span>
          <span>{realtimeSession.model}</span>
          <span>{realtimeSession.reason ?? `${realtimeSession.voice ?? 'voice'} / WebRTC 준비 완료`}</span>
        </article>
      ) : null}
      <label className={css.inputLabel}>
        명령 transcript
        <input
          className={css.textInput}
          data-testid="voice-transcript-input"
          onChange={(event) => setTranscript(event.target.value)}
          value={transcript}
        />
      </label>
      <div className={css.quickCommands}>
        {quickCommands.map((command) => (
          <Button
            key={command}
            onClick={() => {
              setTranscript(command);
              onSubmit(command);
            }}
            size="small"
          >
            {command}
          </Button>
        ))}
      </div>
      {result ? (
        <article className={css.resultBox} data-testid="voice-result">
          <strong>{result.intent}</strong>
          <span>{Math.round(result.confidence * 100)}% confidence</span>
          <span>{Object.values(result.slots).join(' / ') || 'slot 없음'}</span>
        </article>
      ) : null}
      {lastRoutineRun ? (
        <article className={css.resultBox}>
          <strong>루틴 실행 완료</strong>
          <span>{lastRoutineRun.routineId}</span>
          <span>{lastRoutineRun.actions.length}개 action mock 실행</span>
        </article>
      ) : null}
    </section>
  );
}
