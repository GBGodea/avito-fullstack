import { FormEvent, useEffect, useState } from 'react';
import { Save } from 'lucide-react';
import { useNavigate, useParams } from 'react-router-dom';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { ErrorState, LoadingState } from '../components/StateBlock';
import type { AssistantInput, Category } from '../types/api';

const emptyInput: AssistantInput = {
  name: '',
  description: '',
  categoryId: '',
  model: 'gpt-4o-mini',
  systemPrompt: '',
  userPromptExample: '',
  active: true,
  tags: []
};

export function AssistantFormPage() {
  const { id } = useParams();
  const editing = Boolean(id);
  const auth = useAuth();
  const navigate = useNavigate();
  const [categories, setCategories] = useState<Category[]>([]);
  const [input, setInput] = useState<AssistantInput>(emptyInput);
  const [tags, setTags] = useState('');
  const [loading, setLoading] = useState(editing);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!auth.token) return;
    void api.categories(auth.token).then((response) => setCategories(response.items));
  }, [auth.token]);

  useEffect(() => {
    if (!auth.token || !id) return;
    setLoading(true);
    api
      .assistant(auth.token, id)
      .then((assistant) => {
        setInput({
          name: assistant.name,
          description: assistant.description,
          categoryId: assistant.categoryId,
          model: assistant.model,
          systemPrompt: assistant.systemPrompt ?? '',
          userPromptExample: assistant.userPromptExample,
          active: assistant.active,
          tags: assistant.tags
        });
        setTags(assistant.tags.join(', '));
      })
      .catch((err) => setError(err instanceof Error ? err.message : 'Не удалось загрузить ассистента'))
      .finally(() => setLoading(false));
  }, [auth.token, id]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!auth.token) return;
    setSaving(true);
    setError('');
    const payload = { ...input, tags: tags.split(',').map((tag) => tag.trim()).filter(Boolean) };
    try {
      const saved = editing && id ? await api.updateAssistant(auth.token, id, payload) : await api.createAssistant(auth.token, payload);
      navigate(`/assistants/${saved.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось сохранить ассистента');
    } finally {
      setSaving(false);
    }
  }

  function patch<K extends keyof AssistantInput>(key: K, value: AssistantInput[K]) {
    setInput((current) => ({ ...current, [key]: value }));
  }

  if (loading) return <LoadingState />;
  if (error && editing && !input.name) return <ErrorState message={error} />;

  return (
    <section className="narrowPage">
      <div className="pageHeader">
        <div>
          <h1>{editing ? 'Редактирование ассистента' : 'Новый ассистент'}</h1>
          <p>Настройки каталога и backend-промпт для запуска.</p>
        </div>
      </div>
      <form className="form panelForm" onSubmit={submit}>
        <label>
          Название
          <input value={input.name} onChange={(event) => patch('name', event.target.value)} required />
        </label>
        <label>
          Описание
          <textarea value={input.description} onChange={(event) => patch('description', event.target.value)} required rows={3} />
        </label>
        <label>
          Категория
          <select value={input.categoryId} onChange={(event) => patch('categoryId', event.target.value)} required>
            <option value="">Выберите категорию</option>
            {categories.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </select>
        </label>
        <label>
          Модель
          <input value={input.model} onChange={(event) => patch('model', event.target.value)} required />
        </label>
        <label>
          System prompt
          <textarea value={input.systemPrompt} onChange={(event) => patch('systemPrompt', event.target.value)} required rows={6} />
        </label>
        <label>
          Пример пользовательского контекста
          <textarea value={input.userPromptExample} onChange={(event) => patch('userPromptExample', event.target.value)} rows={3} />
        </label>
        <label>
          Теги
          <input value={tags} onChange={(event) => setTags(event.target.value)} placeholder="code, review, quick" />
        </label>
        <label className="checkRow">
          <input type="checkbox" checked={input.active} onChange={(event) => patch('active', event.target.checked)} />
          Ассистент включён
        </label>
        {error && <div className="inlineError">{error}</div>}
        <button className="primaryButton" disabled={saving}>
          <Save aria-hidden="true" /> {saving ? 'Сохранение...' : 'Сохранить'}
        </button>
      </form>
    </section>
  );
}
