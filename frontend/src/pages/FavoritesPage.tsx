import { useEffect, useState } from 'react';
import { Heart, Play } from 'lucide-react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Pagination } from '../components/Pagination';
import { EmptyState, ErrorState, LoadingState } from '../components/StateBlock';
import type { Assistant, Page } from '../types/api';

export function FavoritesPage() {
  const auth = useAuth();
  const [page, setPage] = useState(1);
  const [data, setData] = useState<Page<Assistant> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!auth.token) return;
    setLoading(true);
    api
      .favorites(auth.token, { page, pageSize: 9 })
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : 'Не удалось загрузить избранное'))
      .finally(() => setLoading(false));
  }, [auth.token, page]);

  async function remove(assistant: Assistant) {
    if (!auth.token || !data) {
      return;
    }
    await api.setFavorite(auth.token, assistant.id, false);
    setData({ ...data, items: data.items.filter((item) => item.id !== assistant.id), total: data.total - 1 });
  }

  return (
    <section className="pageStack">
      <div className="pageHeader">
        <div>
          <h1>Избранное</h1>
          <p>Быстрый доступ к отмеченным ассистентам.</p>
        </div>
      </div>
      {loading && <LoadingState />}
      {error && <ErrorState message={error} />}
      {!loading && !error && data && data.items !== null && data.items.length === 0 && <EmptyState title="Избранных ассистентов нет" />}
      {!loading && !error && data && data.items !== null && data.items.length > 0 && (
        <>
          <div className="assistantGrid">
            {data.items.map((assistant) => (
              <article key={assistant.id} className="assistantCard">
                <div className="cardHeader">
                  <div>
                    <h2>{assistant.name}</h2>
                    <span>{assistant.category?.name}</span>
                  </div>
                  <button className="iconButton selected" onClick={() => remove(assistant)} title="Убрать">
                    <Heart aria-hidden="true" fill="currentColor" />
                  </button>
                </div>
                <p>{assistant.description}</p>
                <Link to={`/assistants/${assistant.id}`} className="iconTextButton">
                  <Play aria-hidden="true" /> Открыть
                </Link>
              </article>
            ))}
          </div>
          <Pagination page={data.page} pageSize={data.pageSize} total={data.total} onPage={setPage} />
        </>
      )}
    </section>
  );
}
