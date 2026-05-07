export interface Signal {
  id: string;
  component_id: string;
  payload: any;
  timestamp: string;
}

export interface WorkItem {
  id: string;
  component_id: string;
  state: WorkItemState;
  signal_ids: string[];
  created_at: string;
  updated_at: string;
  rca_id?: string;
}

export type WorkItemState = 'OPEN' | 'INVESTIGATING' | 'RESOLVED' | 'CLOSED';

export interface RCA {
  id: string;
  work_item_id: string;
  start_time: string;
  end_time: string;
  category: string;
  fix_applied: string;
  prevention_steps: string;
  submitted_at: string;
}

export interface MTTR {
  component_id: string;
  mttr_seconds: number;
  first_signal: string;
  rca_time: string;
}

export interface AlertInfo {
  component_id: string;
  severity: 'P0' | 'P1' | 'P2' | 'P3';
  message: string;
  work_item_id: string;
  timestamp: string;
}
