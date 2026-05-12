import { ThumbsDown, ThumbsUp } from 'lucide-react';
import { StatusBadge } from './StatusBadge';
import type { AssistantRun, Rating } from '../types/api';

interface RunTableProps {
  runs: AssistantRun[];
  admin?: boolean;
  expanded: string | null;
  onExpand(id: string | null): void;
  onRate?: (runId: string, rating: Rating) => void;
}

export function RunTable({ runs, admin = false, expanded, onExpand, onRate }: RunTableProps) {
  return (
    <div className="tableWrap">
      <table>
        <thead>
          <tr>
            <th>Ассистент</th>
            {admin && <th>Пользователь</th>}
            <th>Статус</th>
            <th>Дата</th>
            <th>Контекст</th>
            <th>Ответ</th>
            {onRate && <th>Оценка</th>}
          </tr>
        </thead>
        <tbody>
          {runs.map((run) => (
            <tr key={run.id}>
              <td>{run.assistantName ?? run.assistantId}</td>
              {admin && <td>{run.userEmail ?? run.userId}</td>}
              <td>
                <StatusBadge status={run.status} />
              </td>
              <td>{new Date(run.createdAt).toLocaleString()}</td>
              <td className="mutedCell">{run.userPrompt}</td>
              <td>
                <button className="linkButton" onClick={() => onExpand(expanded === run.id ? null : run.id)}>
                  {expanded === run.id ? 'Скрыть' : 'Открыть'}
                </button>
                {expanded === run.id && (
                  <pre className="runOutput">{run.status === 'failed' ? run.error : run.output}</pre>
                )}
              </td>
              {onRate && (
                <td>
                  <div className="ratingButtons">
                    <button
                      className={run.rating === 'like' ? 'iconButton selected' : 'iconButton'}
                      onClick={() => onRate(run.id, 'like')}
                      title="Нравится"
                    >
                      <ThumbsUp aria-hidden="true" />
                    </button>
                    <button
                      className={run.rating === 'dislike' ? 'iconButton selected' : 'iconButton'}
                      onClick={() => onRate(run.id, 'dislike')}
                      title="Не нравится"
                    >
                      <ThumbsDown aria-hidden="true" />
                    </button>
                  </div>
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
