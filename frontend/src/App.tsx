import { Navigate, Route, Routes } from 'react-router-dom';
import { ProtectedRoute } from './auth/ProtectedRoute';
import { Layout } from './components/Layout';
import { AdminRunsPage } from './pages/AdminRunsPage';
import { AssistantDetailPage } from './pages/AssistantDetailPage';
import { AssistantFormPage } from './pages/AssistantFormPage';
import { AssistantsPage } from './pages/AssistantsPage';
import { CategoryFormPage } from './pages/CategoryFormPage';
import { FavoritesPage } from './pages/FavoritesPage';
import { LoginPage } from './pages/LoginPage';
import { RunsPage } from './pages/RunsPage';

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<ProtectedRoute />}>
        <Route element={<Layout />}>
          <Route path="/" element={<Navigate to="/assistants" replace />} />
          <Route path="/assistants" element={<AssistantsPage />} />
          <Route path="/assistants/:id" element={<AssistantDetailPage />} />
          <Route path="/favorites" element={<FavoritesPage />} />
          <Route path="/runs/my" element={<RunsPage />} />
          <Route element={<ProtectedRoute roles={['admin']} />}>
            <Route path="/admin/categories/new" element={<CategoryFormPage />} />
            <Route path="/admin/assistants/new" element={<AssistantFormPage />} />
            <Route path="/admin/assistants/:id/edit" element={<AssistantFormPage />} />
            <Route path="/admin/runs" element={<AdminRunsPage />} />
          </Route>
        </Route>
      </Route>
      <Route path="*" element={<Navigate to="/assistants" replace />} />
    </Routes>
  );
}
