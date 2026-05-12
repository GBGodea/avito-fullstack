import { useEffect, useMemo, useState } from 'react';
import { Edit, Heart, Play, Search, X } from 'lucide-react';
import { Link, useSearchParams } from 'react-router-dom';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { EmptyState, ErrorState, LoadingState } from '../components/StateBlock';
import { Pagination } from '../components/Pagination';
import type { Assistant, Category, Page } from '../types/api';

export function AssistantsPage() {
  const auth = useAuth();
  const [params, setParams] = useSearchParams();
  const [categories, setCategories] = useState<Category[]>([]);
  const [data, setData] = useState<Page<Assistant> | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  const filters = useMemo(
    () => ({
      categoryId: params.get('categoryId') ?? '',
      search: params.get('search') ?? '',
      includeInactive: params.get('includeInactive') === 'true',
      page: Number(params.get('page') ?? '1'),
      pageSize: 9
    }),
    [params]
  );

  useEffect(() => {
    if (!auth.token) return;
    void api.categories(auth.token).then((response) => setCategories(response.items));
  }, [auth.token]);

  useEffect(() => {
    if (!auth.token) return;
    let cancelled = false;
    setLoading(true);
    setError('');
    api
      .assistants(auth.token, filters)
      .then((response) => {
        if (!cancelled) setData(response);
      })
      .catch((err) => {
        if (!cancelled) setError(err instanceof Error ? err.message : 'Ошибка каталога');
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [auth.token, filters]);

  function update(next: Record<string, string | boolean | number>) {
    const copy = new URLSearchParams(params);
    Object.entries(next).forEach(([key, value]) => {
      if (value === '' || value === false || value === 1) copy.delete(key);
      else copy.set(key, String(value));
    });
    if (!('page' in next)) copy.delete('page');
    setParams(copy);
  }

  async function toggleFavorite(assistant: Assistant) {
    if (!auth.token || !data) return;
    await api.setFavorite(auth.token, assistant.id, !assistant.favorite);
    setData({
      ...data,
      items: data.items.map((item) => (item.id === assistant.id ? { ...item, favorite: !item.favorite } : item))
    });
  }

  return (
    <section className="pageStack">
      <div className="pageHeader">
        <div>
          <h1>Каталог ассистентов</h1>
          <p>Поиск, фильтрация по категориям и запуск подходящего ассистента.</p>
        </div>
        {auth.role === 'admin' && <Link className="primaryLink" to="/admin/assistants/new">Создать</Link>}
      </div>

      <div className="toolbar">
        <label className="searchBox">
          <Search aria-hidden="true" />
          <input
            value={filters.search}
            onChange={(event) => update({ search: event.target.value })}
            placeholder="Название или описание"
          />
          {filters.search && (
            <button className="iconButton subtle" onClick={() => update({ search: '' })} title="Очистить">
              <X aria-hidden="true" />
            </button>
          )}
        </label>
        <select value={filters.categoryId} onChange={(event) => update({ categoryId: event.target.value })}>
          <option value="">Все категории</option>
          {categories.map((category) => (
            <option key={category.id} value={category.id}>
              {category.name}
            </option>
          ))}
        </select>
        {auth.role === 'admin' && (
          <label className="checkRow compact">
            <input
              type="checkbox"
              checked={filters.includeInactive}
              onChange={(event) => update({ includeInactive: event.target.checked })}
            />
            Показать неактивных
          </label>
        )}
      </div>

      {loading && <LoadingState />}
      {error && <ErrorState message={error} />}
      {!loading && !error && data && data.items.length === 0 && <EmptyState title="Ассистенты не найдены" />}
      {!loading && !error && data && data.items.length > 0 && (
        <>
          <div className="assistantGrid">
            {data.items.map((assistant) => (
              <article key={assistant.id} className={assistant.active ? 'assistantCard' : 'assistantCard inactive'}>
                <div className="cardHeader">
                  <div>
                    <h2>{assistant.name}</h2>
                    <span>{assistant.category?.name}</span>
                  </div>
                  <button className="iconButton" onClick={() => toggleFavorite(assistant)} title="Избранное">
                    <Heart aria-hidden="true" fill={assistant.favorite ? 'currentColor' : 'none'} />
                  </button>
                </div>
                <p>{assistant.description}</p>
                <div className="tagRow">
                  {assistant.tags.map((tag) => (
                    <span key={tag}>{tag}</span>
                  ))}
                </div>
                <div className="cardMeta">
                  <span>{assistant.model}</span>
                  <span>{assistant.active ? 'active' : 'inactive'}</span>
                </div>
                <div className="cardActions">
                  <Link to={`/assistants/${assistant.id}`} className="iconTextButton">
                    <Play aria-hidden="true" /> Открыть
                  </Link>
                  {auth.role === 'admin' && (
                    <Link to={`/admin/assistants/${assistant.id}/edit`} className="iconTextButton">
                      <Edit aria-hidden="true" /> Редактировать
                    </Link>
                  )}
                </div>
              </article>
            ))}
          </div>
          <Pagination
            page={data.page}
            pageSize={data.pageSize}
            total={data.total}
            onPage={(page) => update({ page })}
          />
        </>
      )}
    </section>
  );
}
