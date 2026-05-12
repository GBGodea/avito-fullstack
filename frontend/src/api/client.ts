import type {
  ApiErrorPayload,
  Assistant,
  AssistantInput,
  AssistantRun,
  AuthResponse,
  Category,
  Page,
  Rating,
  Role,
  RunStatus
} from '../types/api';

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

export class ApiError extends Error {
  status: number;
  payload?: unknown;

  constructor(message: string, status: number, payload?: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.payload = payload;
  }
}

interface RequestOptions extends RequestInit {
  token?: string | null;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers = new Headers(options.headers);
  if (!headers.has('Content-Type') && options.body) {
    headers.set('Content-Type', 'application/json');
  }
  if (options.token) {
    headers.set('Authorization', `Bearer ${options.token}`);
  }
  const response = await fetch(`${API_URL}${path}`, { ...options, headers });
  const contentType = response.headers.get('content-type') ?? '';
  const payload = contentType.includes('application/json') ? await response.json() : undefined;
  if (!response.ok) {
    const errorPayload = payload as ApiErrorPayload | undefined;
    throw new ApiError(errorPayload?.error ?? `Request failed with ${response.status}`, response.status, payload);
  }
  return payload as T;
}

export const api = {
  dummyLogin(role: Role) {
    return request<AuthResponse>('/dummyLogin', {
      method: 'POST',
      body: JSON.stringify({ role })
    });
  },
  register(email: string, password: string) {
    return request<AuthResponse>('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password })
    });
  },
  login(email: string, password: string) {
    return request<AuthResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password })
    });
  },
  categories(token: string) {
    return request<{ items: Category[] }>('/categories', { token });
  },
  createCategory(token: string, input: Pick<Category, 'name' | 'description'>) {
    return request<Category>('/categories', {
      method: 'POST',
      token,
      body: JSON.stringify(input)
    });
  },
  assistants(
    token: string,
    params: {
      categoryId?: string;
      search?: string;
      includeInactive?: boolean;
      page?: number;
      pageSize?: number;
    }
  ) {
    const query = toQuery(params);
    return request<Page<Assistant>>(`/assistants${query}`, { token });
  },
  assistant(token: string, id: string) {
    return request<Assistant>(`/assistants/${id}`, { token });
  },
  createAssistant(token: string, input: AssistantInput) {
    return request<Assistant>('/assistants', {
      method: 'POST',
      token,
      body: JSON.stringify(input)
    });
  },
  updateAssistant(token: string, id: string, input: AssistantInput) {
    return request<Assistant>(`/assistants/${id}`, {
      method: 'PUT',
      token,
      body: JSON.stringify(input)
    });
  },
  runAssistant(token: string, id: string, userPrompt: string) {
    return request<AssistantRun>(`/assistants/${id}/run`, {
      method: 'POST',
      token,
      body: JSON.stringify({ userPrompt })
    });
  },
  async runAssistantStream(
    token: string,
    id: string,
    userPrompt: string,
    onChunk: (chunk: string) => void
  ): Promise<AssistantRun> {
    const response = await fetch(`${API_URL}/assistants/${id}/run-stream`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
      body: JSON.stringify({ userPrompt })
    });
    if (!response.ok || !response.body) {
      throw new ApiError(`Stream failed with ${response.status}`, response.status);
    }
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    let doneRun: AssistantRun | undefined;
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const events = buffer.split('\n\n');
      buffer = events.pop() ?? '';
      for (const event of events) {
        const parsed = parseSSE(event);
        if (parsed.event === 'chunk') {
          onChunk((parsed.data as { chunk: string }).chunk);
        }
        if (parsed.event === 'done') {
          doneRun = parsed.data as AssistantRun;
        }
        if (parsed.event === 'error') {
          const payload = parsed.data as { error: string };
          throw new ApiError(payload.error, 502, parsed.data);
        }
      }
    }
    if (!doneRun) {
      throw new ApiError('Stream ended without final run', 502);
    }
    return doneRun;
  },
  myRuns(token: string, params: { status?: RunStatus | ''; page?: number; pageSize?: number }) {
    return request<Page<AssistantRun>>(`/runs/my${toQuery(params)}`, { token });
  },
  adminRuns(
    token: string,
    params: { assistantId?: string; status?: RunStatus | ''; page?: number; pageSize?: number }
  ) {
    return request<Page<AssistantRun>>(`/admin/runs${toQuery(params)}`, { token });
  },
  favorites(token: string, params: { page?: number; pageSize?: number }) {
    return request<Page<Assistant>>(`/favorites${toQuery(params)}`, { token });
  },
  setFavorite(token: string, assistantId: string, favorite: boolean) {
    return request<{ favorite: boolean }>(`/assistants/${assistantId}/favorite`, {
      method: favorite ? 'POST' : 'DELETE',
      token
    });
  },
  rateRun(token: string, runId: string, rating: Rating) {
    return request<{ rating: Rating }>(`/runs/${runId}/rating`, {
      method: 'POST',
      token,
      body: JSON.stringify({ rating })
    });
  }
};

function toQuery(params: Record<string, string | number | boolean | undefined>) {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '' && value !== false) {
      search.set(key, String(value));
    }
  });
  const value = search.toString();
  return value ? `?${value}` : '';
}

function parseSSE(event: string): { event: string; data: unknown } {
  const eventName = event
    .split('\n')
    .find((line) => line.startsWith('event:'))
    ?.replace('event:', '')
    .trim();
  const data = event
    .split('\n')
    .find((line) => line.startsWith('data:'))
    ?.replace('data:', '')
    .trim();
  return { event: eventName ?? 'message', data: data ? JSON.parse(data) : undefined };
}
