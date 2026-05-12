import { FormEvent, useState } from 'react';
import { Save } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';

export function CategoryFormPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!auth.token) return;
    setError('');
    setLoading(true);
    try {
      await api.createCategory(auth.token, { name, description });
      navigate('/assistants');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось создать категорию');
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="narrowPage">
      <div className="pageHeader">
        <div>
          <h1>Новая категория</h1>
          <p>Предметная область для группировки ассистентов.</p>
        </div>
      </div>
      <form className="form panelForm" onSubmit={submit}>
        <label>
          Название
          <input value={name} onChange={(event) => setName(event.target.value)} required maxLength={80} />
        </label>
        <label>
          Описание
          <textarea value={description} onChange={(event) => setDescription(event.target.value)} rows={4} />
        </label>
        {error && <div className="inlineError">{error}</div>}
        <button className="primaryButton" disabled={loading}>
          <Save aria-hidden="true" /> {loading ? 'Сохранение...' : 'Создать'}
        </button>
      </form>
    </section>
  );
}
