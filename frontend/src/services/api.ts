import { WorkItem, WorkItemState, RCA, Signal } from '../types';

const API_BASE = '/api'; // Proxy to backend via Vite config

export const fetchWorkItems = async (): Promise<WorkItem[]> => {
  const resp = await fetch(`${API_BASE}/workitems`);
  if (!resp.ok) throw new Error(`Failed: ${resp.status}`);
  const data = await resp.json();
  return Array.isArray(data) ? data : [];
};

export const fetchWorkItem = async (id: string): Promise<WorkItem> => {
  const resp = await fetch(`${API_BASE}/workitems/${id}`);
  if (!resp.ok) throw new Error(`Failed: ${resp.status}`);
  return resp.json();
};

export const updateWorkItemState = async (
  id: string,
  newState: WorkItemState,
  rcaID?: string
): Promise<void> => {
  const resp = await fetch(`${API_BASE}/workitems/${id}/state`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ state: newState, rca_id: rcaID }),
  });
  if (!resp.ok) throw new Error(`Failed: ${resp.status}`);
};

export const submitRCA = async (
  workItemID: string,
  rca: RCA
): Promise<void> => {
  const resp = await fetch(`${API_BASE}/workitems/${workItemID}/rca`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(rca),
  });
  if (!resp.ok) throw new Error(`Failed: ${resp.status}`);
};

export const submitSignal = async (signal: Signal): Promise<void> => {
  const resp = await fetch(`${API_BASE}/ingest`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(signal),
  });
  if (!resp.ok) throw new Error(`Failed: ${resp.status}`);
};

export const fetchSignals = async (): Promise<Signal[]> => {
  const resp = await fetch(`${API_BASE}/signals`);
  if (!resp.ok) throw new Error(`Failed: ${resp.status}`);
  return resp.json();
};

export const fetchHealth = async (): Promise<string> => {
  const resp = await fetch(`${API_BASE}/health`);
  return resp.text();
};
