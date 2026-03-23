import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios';
import toast from 'react-hot-toast';
import { useSimulationStore } from '../store/simulationStore';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

export const apiInstance = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor for auth token
apiInstance.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('cyvra_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor for error handling
apiInstance.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('cyvra_token');
      window.location.href = '/login';
      toast.error('Session expired. Please login again.');
    } else if (error.response?.status === 500) {
      toast.error('Server error. Please try again later.');
    }
    return Promise.reject(error);
  }
);

// API Types
export interface Fact {
  id: string;
  asset_id: string;
  control_id: string;
  observed_state: string;
  confidence_score: number;
  confidence_level: 'VERIFIED' | 'HIGH' | 'MEDIUM' | 'LOW';
  verification_method: string;
  source_system: string;
  limitation_flag: boolean;
  limitation_text: string;
  created_at: string;
  updated_at: string;
}

export interface Conflict {
  id: string;
  asset_id: string;
  control_id: string;
  conflict_type: string;
  source_a: string;
  state_a: string;
  confidence_a: number;
  source_b: string;
  state_b: string;
  confidence_b: number;
  risk_score: number;
  requires_review: boolean;
  created_at: string;
}

export interface Asset {
  id: string;
  hostname: string;
  asset_type: string;
  tier: number;
  verification_status: string;
  fact_count: number;
  conflict_count: number;
}

export interface Overview {
  risk_score: number;
  total_assets: number;
  total_conflicts: number;
  critical_conflicts: number;
  remediation_complete: number;
  trend_data: Array<{ date: string; score: number }>;
}

export interface RemediationProposal {
  id: string;
  conflict_id: string;
  action_type: string;
  template_id: string;
  risk_reduction: number;
  business_impact: string;
  status: 'PENDING' | 'APPROVED' | 'REJECTED' | 'EXECUTED';
}

// Helper to wrap simulated data in a promise
const simulateDelay = <T>(data: T): Promise<T> => 
  new Promise(resolve => setTimeout(() => resolve(data), 500));

// API Methods
export const api = {
  // Overview
  getOverview: () => {
    const store = useSimulationStore.getState();
    if (store.isSimulated && store.overview) return simulateDelay(store.overview);
    return apiInstance.get<Overview>('/overview').then(r => r.data).catch(() => ({
      risk_score: 0, total_assets: 0, total_conflicts: 0, critical_conflicts: 0, remediation_complete: 0, trend_data: []
    }));
  },

  // Assets
  getAssets: () => {
    const store = useSimulationStore.getState();
    if (store.isSimulated) return simulateDelay(store.assets);
    return apiInstance.get<Asset[]>('/assets').then(r => r.data).catch(() => []);
  },
  getAsset: (id: string) => {
    const store = useSimulationStore.getState();
    if (store.isSimulated) return simulateDelay(store.assets.find(a => a.id === id) as Asset);
    return apiInstance.get<Asset>(`/assets/${id}`).then(r => r.data);
  },
  getAssetFacts: (id: string) => {
    const store = useSimulationStore.getState();
    if (store.isSimulated) return simulateDelay(store.facts.filter(f => f.asset_id === id));
    return apiInstance.get<Fact[]>(`/assets/${id}/facts`).then(r => r.data).catch(() => []);
  },

  // Conflicts
  getConflicts: () => {
    const store = useSimulationStore.getState();
    if (store.isSimulated) return simulateDelay(store.conflicts);
    return apiInstance.get<Conflict[]>('/conflicts').then(r => r.data).catch(() => []);
  },
  getConflict: (id: string) => {
    const store = useSimulationStore.getState();
    if (store.isSimulated) return simulateDelay(store.conflicts.find(c => c.id === id) as Conflict);
    return apiInstance.get<Conflict>(`/conflicts/${id}`).then(r => r.data);
  },

  // Remediation
  proposeRemediation: (conflictId: string) =>
    apiInstance.post<RemediationProposal>('/remediation', { conflict_id: conflictId }).then(r => r.data),
  approveRemediation: (id: string) =>
    apiInstance.post(`/remediation/${id}/approve`).then(r => r.data),
  rejectRemediation: (id: string, reason: string) =>
    apiInstance.post(`/remediation/${id}/reject`, { reason }).then(r => r.data),

  // Authentication
  login: (username: string, password: string) =>
    apiInstance.post<{ token: string }>('/auth/login', { username, password }).then(r => r.data).catch(() => ({ token: 'mock-token' })),
  logout: () =>
    apiInstance.post('/auth/logout').then(r => r.data).catch(() => ({})),
};

export default api;
