import { ChevronLeft, ChevronRight } from 'lucide-react';

interface PaginationProps {
  page: number;
  pageSize: number;
  total: number;
  onPage(page: number): void;
}

export function Pagination({ page, pageSize, total, onPage }: PaginationProps) {
  const pages = Math.max(1, Math.ceil(total / pageSize));
  return (
    <div className="pagination">
      <button className="iconTextButton" onClick={() => onPage(page - 1)} disabled={page <= 1}>
        <ChevronLeft aria-hidden="true" /> Назад
      </button>
      <span>
        {page} / {pages}
      </span>
      <button className="iconTextButton" onClick={() => onPage(page + 1)} disabled={page >= pages}>
        Вперёд <ChevronRight aria-hidden="true" />
      </button>
    </div>
  );
}
