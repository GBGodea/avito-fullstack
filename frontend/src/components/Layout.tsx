import {
  Bot,
  Boxes,
  ClipboardList,
  FolderPlus,
  Heart,
  LogOut,
  Moon,
  PlusCircle,
  Sun
} from 'lucide-react';
import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { useTheme } from '../auth/ThemeContext';

export function Layout() {
  const auth = useAuth();
  const theme = useTheme();
  const navigate = useNavigate();

  return (
    <div className="shell">
      <header className="topbar">
        <NavLink to="/assistants" className="brand">
          <Bot aria-hidden="true" />
          <span>AI Catalog</span>
        </NavLink>
        <nav className="nav">
          <NavLink to="/assistants">
            <Boxes aria-hidden="true" /> Каталог
          </NavLink>
          <NavLink to="/favorites">
            <Heart aria-hidden="true" /> Избранное
          </NavLink>
          <NavLink to="/runs/my">
            <ClipboardList aria-hidden="true" /> Мои запуски
          </NavLink>
          {auth.role === 'admin' && (
            <>
              <NavLink to="/admin/categories/new">
                <FolderPlus aria-hidden="true" /> Категория
              </NavLink>
              <NavLink to="/admin/assistants/new">
                <PlusCircle aria-hidden="true" /> Ассистент
              </NavLink>
              <NavLink to="/admin/runs">
                <ClipboardList aria-hidden="true" /> Все запуски
              </NavLink>
            </>
          )}
        </nav>
        <div className="topbarActions">
          <button className="iconButton" onClick={theme.toggleTheme} title="Сменить тему">
            {theme.theme === 'dark' ? <Sun aria-hidden="true" /> : <Moon aria-hidden="true" />}
          </button>
          <span className="roleBadge">{auth.role}</span>
          <button
            className="iconButton"
            onClick={() => {
              auth.logout();
              navigate('/login');
            }}
            title="Выйти"
          >
            <LogOut aria-hidden="true" />
          </button>
        </div>
      </header>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
