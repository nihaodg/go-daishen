/**
 * DeepAudit Go Backend API Client
 * 适配 Go 后端的 TypeScript 客户端
 */

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8000/api/v1';

interface ApiClientOptions {
  headers?: Record<string, string>;
  credentials?: RequestCredentials;
}

class ApiClient {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string = API_BASE_URL) {
    this.baseURL = baseURL;
    this.token = localStorage.getItem('token');
  }

  setToken(token: string) {
    this.token = token;
    localStorage.setItem('token', token);
  }

  clearToken() {
    this.token = null;
    localStorage.removeItem('token');
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown,
    options: ApiClientOptions = {}
  ): Promise<T> {
    const url = `${this.baseURL}${path}`;
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...options.headers,
    };

    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`;
    }

    const response = await fetch(url, {
      method,
      headers,
      credentials: options.credentials || 'include',
      body: body ? JSON.stringify(body) : undefined,
    });

    if (response.status === 401) {
      this.clearToken();
      window.location.href = '/login';
      throw new Error('Unauthorized');
    }

    if (!response.ok) {
      const error = await response.json().catch(() => ({ message: 'Request failed' }));
      throw new Error(error.message || `HTTP ${response.status}`);
    }

    return response.json();
  }

  get<T>(path: string, options?: ApiClientOptions): Promise<T> {
    return this.request<T>('GET', path, undefined, options);
  }

  post<T>(path: string, body?: unknown, options?: ApiClientOptions): Promise<T> {
    return this.request<T>('POST', path, body, options);
  }

  put<T>(path: string, body?: unknown, options?: ApiClientOptions): Promise<T> {
    return this.request<T>('PUT', path, body, options);
  }

  delete<T>(path: string, options?: ApiClientOptions): Promise<T> {
    return this.request<T>('DELETE', path, undefined, options);
  }
}

export const apiClient = new ApiClient();

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  full_name?: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface User {
  id: string;
  email: string;
  full_name?: string;
  avatar_url?: string;
  role: string;
  created_at: string;
}

export interface InstantAnalysisRequest {
  code: string;
  language: string;
  prompt_template_id?: string;
}

export interface Issue {
  type: string;
  severity: 'critical' | 'high' | 'medium' | 'low';
  title: string;
  description: string;
  suggestion: string;
  line: number;
  column?: number;
  code_snippet: string;
  ai_explanation?: string;
}

export interface AnalysisResult {
  issues: Issue[];
  quality_score: number;
  summary: {
    total_issues: number;
    critical_issues: number;
    high_issues: number;
    medium_issues: number;
    low_issues: number;
  };
  metrics: {
    complexity: number;
    maintainability: number;
    security: number;
    performance: number;
  };
  analysis_id?: string;
  analysis_time?: number;
}

export interface InstantAnalysis extends AnalysisResult {
  id: string;
  user_id: string;
  language: string;
  issues_count: number;
  quality_score: number;
  analysis_time: number;
  created_at: string;
}

export interface Project {
  id: string;
  name: string;
  description?: string;
  source_type: 'repository' | 'zip';
  repository_url?: string;
  repository_type?: string;
  default_branch: string;
  programming_languages: string;
  owner_id: string;
  is_active: boolean;
  created_at: string;
  owner?: User;
}

export interface AuditTask {
  id: string;
  project_id: string;
  task_type: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
  branch_name?: string;
  exclude_patterns: string;
  scan_config: string;
  total_files: number;
  scanned_files: number;
  total_lines: number;
  issues_count: number;
  quality_score: number;
  started_at?: string;
  completed_at?: string;
  created_by: string;
  created_at: string;
  project?: Project;
  creator?: User;
}

export const authApi = {
  login: (data: LoginRequest) => apiClient.post<AuthResponse>('/auth/login', data),
  register: (data: RegisterRequest) => apiClient.post<AuthResponse>('/auth/register', data),
  getProfile: () => apiClient.get<User>('/auth/profile'),
  updateProfile: (data: Partial<User>) => apiClient.put<User>('/auth/profile', data),
  changePassword: (old_password: string, new_password: string) =>
    apiClient.post('/auth/change-password', { old_password, new_password }),
};

export const scanApi = {
  instantAnalysis: (data: InstantAnalysisRequest) =>
    apiClient.post<AnalysisResult>('/scan/instant', data),
  getHistory: () => apiClient.get<InstantAnalysis[]>('/scan/instant/history'),
  deleteAnalysis: (id: string) =>
    apiClient.delete(`/scan/instant/history/${id}`),
  deleteAllAnalysis: () =>
    apiClient.delete('/scan/instant/history'),
  exportPDF: (id: string): Promise<Blob> =>
    fetch(`${API_BASE_URL}/scan/instant/history/${id}/report/pdf`, {
      headers: {
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
    }).then(res => res.blob()),
};

export const projectApi = {
  create: (data: Partial<Project>) => apiClient.post<Project>('/projects/', data),
  list: () => apiClient.get<Project[]>('/projects/'),
  get: (id: string) => apiClient.get<Project>(`/projects/${id}`),
  update: (id: string, data: Partial<Project>) =>
    apiClient.put<Project>(`/projects/${id}`, data),
  delete: (id: string) => apiClient.delete(`/projects/${id}`),
  getStats: (id: string) =>
    apiClient.get<{
      total_tasks: number;
      completed_tasks: number;
      total_issues: number;
      resolved_issues: number;
      avg_quality_score: number;
    }>(`/projects/${id}/stats`),
};

export const taskApi = {
  create: (data: Partial<AuditTask>) => apiClient.post<AuditTask>('/tasks/', data),
  list: (projectId?: string) =>
    apiClient.get<AuditTask[]>(`/tasks/${projectId ? `?project_id=${projectId}` : ''}`),
  get: (id: string) => apiClient.get<AuditTask>(`/tasks/${id}`),
  getIssues: (id: string) => apiClient.get<AuditIssue[]>(`/tasks/${id}/issues`),
  cancel: (id: string) => apiClient.post(`/tasks/${id}/cancel`),
  updateIssueStatus: (issueId: string, status: string) =>
    apiClient.put(`/tasks/issues/${issueId}/status`, { status }),
};

export interface AuditIssue {
  id: string;
  task_id: string;
  file_path: string;
  line_number?: number;
  column_number?: number;
  issue_type: string;
  severity: string;
  title: string;
  message?: string;
  description?: string;
  suggestion?: string;
  code_snippet?: string;
  ai_explanation?: string;
  status: 'open' | 'resolved' | 'false_positive';
  resolved_by?: string;
  resolved_at?: string;
  created_at: string;
}

export interface AgentTask {
  id: string;
  project_id: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
  current_phase?: string;
  progress: number;
  findings_count: number;
  verified_count: number;
  created_at: string;
  completed_at?: string;
  project?: Project;
}

export interface AgentFinding {
  id: string;
  type: string;
  severity: 'critical' | 'high' | 'medium' | 'low';
  title: string;
  description: string;
  file_path: string;
  line_start: number;
  line_end?: number;
  code_snippet?: string;
  confidence: number;
  needs_verification: boolean;
  verified: boolean;
  proof_of_concept?: string;
  suggestion: string;
  created_at: string;
}

export const agentTaskApi = {
  create: (projectId: string, taskType?: string) =>
    apiClient.post<AgentTask>('/agent-tasks/', { project_id: projectId, task_type: taskType }),
  list: (projectId?: string) =>
    apiClient.get<AgentTask[]>(`/agent-tasks/${projectId ? `?project_id=${projectId}` : ''}`),
  get: (id: string) => apiClient.get<AgentTask>(`/agent-tasks/${id}`),
  getFindings: (id: string) => apiClient.get<AgentFinding[]>(`/agent-tasks/${id}/findings`),
  quickScan: (code: string, language: string) =>
    apiClient.post<{ findings: AgentFinding[]; statistics: ScanStatistics }>('/agent-tasks/quick-scan', {
      code,
      language,
    }),
};

export interface ScanStatistics {
  total_lines: number;
  scanned_lines: number;
  issues_found: number;
  scan_time_ms: number;
}

export interface AuditRule {
  id: string;
  name: string;
  description?: string;
  rule_type: string;
  language?: string;
  pattern?: string;
  severity: string;
  is_active: boolean;
  created_by?: string;
  created_at: string;
}

export interface PromptTemplate {
  id: string;
  name: string;
  description?: string;
  template_type: string;
  content_zh?: string;
  content_en?: string;
  variables: Record<string, string>;
  is_default: boolean;
  is_system: boolean;
  is_active: boolean;
  sort_order: number;
  created_by?: string;
  created_at: string;
}

export const ruleApi = {
  list: () => apiClient.get<AuditRule[]>('/rules/'),
  get: (id: string) => apiClient.get<AuditRule>(`/rules/${id}`),
  create: (data: Partial<AuditRule>) => apiClient.post<AuditRule>('/rules/', data),
  update: (id: string, data: Partial<AuditRule>) =>
    apiClient.put<AuditRule>(`/rules/${id}`, data),
  delete: (id: string) => apiClient.delete(`/rules/${id}`),
};

export const promptApi = {
  list: (params?: { template_type?: string; is_active?: boolean }) => {
    const query = new URLSearchParams();
    if (params?.template_type) query.set('template_type', params.template_type);
    if (params?.is_active !== undefined) query.set('is_active', String(params.is_active));
    const qs = query.toString();
    return apiClient.get<PromptTemplate[]>(`/prompts/${qs ? `?${qs}` : ''}`);
  },
  get: (id: string) => apiClient.get<PromptTemplate>(`/prompts/${id}`),
  create: (data: Partial<PromptTemplate>) => apiClient.post<PromptTemplate>('/prompts/', data),
  update: (id: string, data: Partial<PromptTemplate>) =>
    apiClient.put<PromptTemplate>(`/prompts/${id}`, data),
  delete: (id: string) => apiClient.delete(`/prompts/${id}`),
  setDefault: (id: string) => apiClient.post(`/prompts/${id}/set-default`),
  test: (content: string, language: string, code: string) =>
    apiClient.post<{ success: boolean; result: unknown; execution_time: number }>('/prompts/test', {
      content,
      language,
      code,
    }),
};

export default apiClient;
