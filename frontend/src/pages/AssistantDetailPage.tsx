import { FormEvent, useEffect, useState } from 'react';
import { Heart, Send, Zap } from 'lucide-react';
import { Link, useParams } from 'react-router-dom';
import { ApiError, api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { ErrorState, LoadingState } from '../components/StateBlock';
import { StatusBadge } from '../components/StatusBadge';
import type { Assistant, AssistantRun } from '../types/api';

export function AssistantDetailPage() {
  const { id } = useParams();
  const auth = useAuth();
  const [assistant, setAssistant] = useState<Assistant | null>(null);
  const [prompt, setPrompt] = useState('');
  const [run, setRun] = useState<AssistantRun | null>(null);
  const [stream, setStream] = useState(false);
  const [streamOutput, setStreamOutput] = useState('');
  const [loading, setLoading] = useState(true);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!auth.token || !id) return;
    setLoading(true);
    setError('');
    api
      .assistant(auth.token, id)
      .then((response) => {
        setAssistant(response);
        setPrompt(response.userPromptExample ?? '');
      })
      .catch((err) => setError(err instanceof Error ? err.message : 'Ассистент не найден'))
      .finally(() => setLoading(false));
  }, [auth.token, id]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!auth.token || !assistant) return;
    setRun(null);
    setError('');
    setStreamOutput('');
    setRunning(true);
    try {
      if (stream) {
        const result = await api.runAssistantStream(auth.token, assistant.id, prompt, (chunk) =>
          setStreamOutput((value) => value + chunk)
        );
        setRun(result);
      } else {
        setRun(await api.runAssistant(auth.token, assistant.id, prompt));
      }
    } catch (err) {
      if (err instanceof ApiError && err.payload && typeof err.payload === 'object' && 'run' in err.payload) {
        setRun((err.payload as { run: AssistantRun }).run);
      }
      setError(err instanceof Error ? err.message : 'Запуск завершился ошибкой');
    } finally {
      setRunning(false);
    }
  }

  async function toggleFavorite() {
    if (!auth.token || !assistant) return;
    const response = await api.setFavorite(auth.token, assistant.id, !assistant.favorite);
    setAssistant({ ...assistant, favorite: response.favorite });
  }

  if (loading) return <LoadingState />;
  if (error && !assistant) return <ErrorState message={error} />;
  if (!assistant) return <ErrorState message="Ассистент не найден" />;

  return (
    <section className="detailLayout">
      <article className="detailMain">
        <div className="pageHeader">
          <div>
            <h1>{assistant.name}</h1>
            <p>{assistant.description}</p>
          </div>
          <button className="iconTextButton" onClick={toggleFavorite}>
            <Heart aria-hidden="true" fill={assistant.favorite ? 'currentColor' : 'none'} />
            {assistant.favorite ? 'В избранном' : 'В избранное'}
          </button>
        </div>
        <div className="infoGrid">
          <div>
            <span>Категория</span>
            <strong>{assistant.category?.name}</strong>
          </div>
          <div>
            <span>Модель</span>
            <strong>{assistant.model}</strong>
          </div>
          <div>
            <span>Статус</span>
            <strong>{assistant.active ? 'active' : 'inactive'}</strong>
          </div>
        </div>
        <form onSubmit={submit} className="form runForm">
          <label>
            Пользовательский контекст
            <textarea value={prompt} onChange={(event) => setPrompt(event.target.value)} rows={8} required />
          </label>
          <label className="checkRow">
            <input type="checkbox" checked={stream} onChange={(event) => setStream(event.target.checked)} />
            Streaming-ответ
          </label>
          <button className="primaryButton" disabled={running || !assistant.active}>
            {stream ? <Zap aria-hidden="true" /> : <Send aria-hidden="true" />}
            {running ? 'Запуск...' : 'Запустить'}
          </button>
        </form>
        {error && <div className="inlineError">{error}</div>}
        {(streamOutput || run) && (
          <section className="resultPanel">
            {run && <StatusBadge status={run.status} />}
            <pre>{streamOutput || (run?.status === 'failed' ? run.error : run?.output)}</pre>
            <Link to="/runs/my" className="linkButton">
              История запусков
            </Link>
          </section>
        )}
      </article>
      <aside className="sidePanel">
        <h2>Пример контекста</h2>
        <p>{assistant.userPromptExample}</p>
        <div className="tagRow">
          {assistant.tags.map((tag) => (
            <span key={tag}>{tag}</span>
          ))}
        </div>
        {auth.role === 'admin' && assistant.systemPrompt && (
          <>
            <h2>System prompt</h2>
            <pre>{assistant.systemPrompt}</pre>
          </>
        )}
      </aside>
    </section>
  );
}
