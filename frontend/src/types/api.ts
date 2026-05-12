export type Role = 'admin' | 'user';
export type RunStatus = 'pending' | 'success' | 'failed';
export type Rating = 'like' | 'dislike';

export interface User {
  id: string;
  email: string;
  role: Role;
  createdAt: string;
}

export interface Category {
  id: string;
  name: string;
  description: string;
  createdAt: string;
}

export interface Assistant {
  id: string;
  name: string;
  description: string;
  categoryId: string;
  category?: Category;
  model: string;
  systemPrompt?: string;
  userPromptExample: string;
  active: boolean;
  tags: string[];
  favorite: boolean;
  createdAt: string;
  updatedAt?: string;
}

export interface AssistantRun {
  id: string;
  assistantId: string;
  assistantName?: string;
  userId: string;
  userEmail?: string;
  userPrompt: string;
  output?: string;
  model: string;
  status: RunStatus;
  error?: string;
  rating?: Rating;
  createdAt: string;
  updatedAt?: string;
}

export interface Page<T> {
  items: T[];
  page: number;
  pageSize: number;
  total: number;
}

export interface AuthResponse {
  token: string;
  role: Role;
  user: User;
}

export interface AssistantInput {
  name: string;
  description: string;
  categoryId: string;
  model: string;
  systemPrompt: string;
  userPromptExample: string;
  active: boolean;
  tags: string[];
}

export interface ApiErrorPayload {
  error: string;
  kind?: string;
}
