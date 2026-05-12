import { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Pagination } from '../components/Pagination';
import { RunTable } from '../components/RunTable';
import { EmptyState, ErrorState, LoadingState } from '../components/StateBlock';
import type { AssistantRun, Page, Rating, RunStatus } from '../types/api';

export function RunsPage() {
  const auth = useAuth();
  const [status, setStatus] = useState<RunStatus | ''>('');
  const [page, setPage] = useState(1);
  const [data, setData] = useState<Page<AssistantRun> | null>(null);
  const [expanded, setExpanded] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!auth.token) return;
    setLoading(true);
    setError('');
    api
      .myRuns(auth.token, { status, page, pageSize: 10 })
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : 'Не удалось загрузить историю'))
      .finally(() => setLoading(false));
  }, [auth.token, status, page]);

  async function rate(runId: string, rating: Rating) {
    if (!auth.token || !data) return;
    await api.rateRun(auth.token, runId, rating);
    setData({ ...data, items: data.items.map((run) => (run.id === runId ? { ...run, rating } : run)) });
  }

  return (
    <section className="pageStack">
      <div className="pageHeader">
        <div>
          <h1>Мои запуски</h1>
          <p>Сохранённая история обращений к ассистентам.</p>
        </div>
        <select
          value={status}
          onChange={(event) => {
            setStatus(event.target.value as RunStatus | '');
            setPage(1);
          }}
        >
          <option value="">Все статусы</option>
          <option value="pending">pending</option>
          <option value="success">success</option>
          <option value="failed">failed</option>
        </select>
      </div>
      {loading && <LoadingState />}
      {error && <ErrorState message={error} />}
      {!loading && !error && data && data.items.length === 0 && <EmptyState title="Запусков пока нет" />}
      {!loading && !error && data && data.items.length > 0 && (
        <>
          <RunTable runs={data.items} expanded={expanded} onExpand={setExpanded} onRate={rate} />
          <Pagination page={data.page} pageSize={data.pageSize} total={data.total} onPage={setPage} />
        </>
      )}
    </section>
  );
}
