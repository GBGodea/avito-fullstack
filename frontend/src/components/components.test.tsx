import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { expect, it, vi } from 'vitest';
import { Pagination } from './Pagination';
import { RunTable } from './RunTable';
import { StatusBadge } from './StatusBadge';
import type { AssistantRun } from '../types/api';

it('Pagination disables previous button on first page and moves forward', async () => {
  const onPage = vi.fn();
  render(<Pagination page={1} pageSize={10} total={25} onPage={onPage} />);

  expect(screen.getByRole('button', { name: /назад/i })).toBeDisabled();
  await userEvent.click(screen.getByRole('button', { name: /вперёд/i }));

  expect(onPage).toHaveBeenCalledWith(2);
});

it('RunTable opens full output and sends rating', async () => {
  const onRate = vi.fn();
  const run: AssistantRun = {
    id: 'run-1',
    assistantId: 'assistant-1',
    assistantName: 'Code Reviewer',
    userId: 'user-1',
    userPrompt: 'review code',
    output: 'full answer',
    model: 'gpt-4o-mini',
    status: 'success',
    createdAt: new Date('2026-05-10T10:00:00Z').toISOString()
  };

  function Harness() {
    const [expanded, setExpanded] = useState<string | null>(null);
    return <RunTable runs={[run]} expanded={expanded} onExpand={setExpanded} onRate={onRate} />;
  }

  render(<Harness />);

  await userEvent.click(screen.getByRole('button', { name: /открыть/i }));
  expect(screen.getByText('full answer')).toBeInTheDocument();
  await userEvent.click(screen.getByTitle('Нравится'));
  expect(onRate).toHaveBeenCalledWith('run-1', 'like');
});

it('StatusBadge renders failed status with semantic class', () => {
  render(<StatusBadge status="failed" />);
  expect(screen.getByText('failed')).toHaveClass('status-failed');
});
