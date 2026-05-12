import { FormEvent, useState } from 'react';
import { Bot, LogIn, UserPlus } from 'lucide-react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import type { Role } from '../types/api';

export function LoginPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [mode, setMode] = useState<'dummy' | 'password'>('dummy');
  const [role, setRole] = useState<Role>('user');
  const [email, setEmail] = useState('user@example.com');
  const [password, setPassword] = useState('password123');
  const [register, setRegister] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const from = (location.state as { from?: string } | null)?.from ?? '/assistants';

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError('');
    setLoading(true);
    try {
      if (mode === 'dummy') {
        await auth.loginAs(role);
      } else if (register) {
        await auth.register(email, password);
      } else {
        await auth.login(email, password);
      }
      navigate(from, { replace: true });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось войти');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="loginPage">
      <section className="loginPanel">
        <div className="loginBrand">
          <Bot aria-hidden="true" />
          <div>
            <h1>AI Catalog</h1>
            <p>Каталог прикладных ассистентов</p>
          </div>
        </div>
        <form onSubmit={submit} className="form">
          <div className="segmented">
            <button type="button" className={mode === 'dummy' ? 'active' : ''} onClick={() => setMode('dummy')}>
              Тестовый вход
            </button>
            <button type="button" className={mode === 'password' ? 'active' : ''} onClick={() => setMode('password')}>
              Email
            </button>
          </div>

          {mode === 'dummy' ? (
            <label>
              Роль
              <select value={role} onChange={(event) => setRole(event.target.value as Role)}>
                <option value="user">user</option>
                <option value="admin">admin</option>
              </select>
            </label>
          ) : (
            <>
              <label>
                Email
                <input value={email} onChange={(event) => setEmail(event.target.value)} type="email" required />
              </label>
              <label>
                Пароль
                <input
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  type="password"
                  minLength={8}
                  required
                />
              </label>
              <label className="checkRow">
                <input checked={register} onChange={(event) => setRegister(event.target.checked)} type="checkbox" />
                Создать нового пользователя
              </label>
            </>
          )}

          {error && <div className="inlineError">{error}</div>}
          <button className="primaryButton" disabled={loading}>
            {mode === 'password' && register ? <UserPlus aria-hidden="true" /> : <LogIn aria-hidden="true" />}
            {loading ? 'Вход...' : mode === 'password' && register ? 'Зарегистрироваться' : 'Войти'}
          </button>
        </form>
      </section>
    </main>
  );
}
