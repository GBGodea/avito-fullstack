import { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Pagination } from '../components/Pagination';
import { RunTable } from '../components/RunTable';
import { EmptyState, ErrorState, LoadingState } from '../components/StateBlock';
import type { Assistant, AssistantRun, Page, RunStatus } from '../types/api';

export function AdminRunsPage() {
  const auth = useAuth();
  const [assistantId, setAssistantId] = useState('');
  const [status, setStatus] = useState<RunStatus | ''>('');
  const [assistants, setAssistants] = useState<Assistant[]>([]);
  const [page, setPage] = useState(1);
  const [data, setData] = useState<Page<AssistantRun> | null>(null);
  const [expanded, setExpanded] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!auth.token) return;
    void api.assistants(auth.token, { includeInactive: true, pageSize: 100 }).then((response) => setAssistants(response.items));
  }, [auth.token]);

  useEffect(() => {
    if (!auth.token) return;
    setLoading(true);
    setError('');
    api
      .adminRuns(auth.token, { assistantId, status, page, pageSize: 10 })
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : 'Не удалось загрузить запуски'))
      .finally(() => setLoading(false));
  }, [auth.token, assistantId, status, page]);

  return (
    <section className="pageStack">
      <div className="pageHeader">
        <div>
          <h1>Все запуски</h1>
          <p>Административный журнал обращений к ассистентам.</p>
        </div>
      </div>
      <div className="toolbar">
        <select
          value={assistantId}
          onChange={(event) => {
            setAssistantId(event.target.value);
            setPage(1);
          }}
        >
          <option value="">Все ассистенты</option>
          {assistants.map((assistant) => (
            <option key={assistant.id} value={assistant.id}>
              {assistant.name}
            </option>
          ))}
        </select>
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
          <RunTable runs={data.items} admin expanded={expanded} onExpand={setExpanded} />
          <Pagination page={data.page} pageSize={data.pageSize} total={data.total} onPage={setPage} />
        </>
      )}
    </section>
  );
}
