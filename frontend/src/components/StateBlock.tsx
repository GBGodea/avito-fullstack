export function LoadingState({ title = 'Загрузка данных' }: { title?: string }) {
  return (
    <div className="stateBlock" role="status">
      <span className="spinner" />
      <span>{title}</span>
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="stateBlock errorState" role="alert">
      <span>{message}</span>
      {onRetry && <button onClick={onRetry}>Повторить</button>}
    </div>
  );
}

export function EmptyState({ title }: { title: string }) {
  return <div className="stateBlock emptyState">{title}</div>;
}
