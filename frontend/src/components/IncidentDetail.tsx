import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { fetchWorkItem, updateWorkItemState, submitRCA } from '../services/api';
import type { WorkItem, WorkItemState, RCA } from '../types';
import './IncidentDetail.css';

const IncidentDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [workItem, setWorkItem] = useState<WorkItem | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [newState, setNewState] = useState<WorkItemState | ''>('');
  const [rca, setRca] = useState<Partial<RCA>>({
    start_time: '',
    end_time: '',
    category: '',
    fix_applied: '',
    prevention_steps: '',
  });
  const [rcaError, setRcaError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const loadWorkItem = async () => {
    if (!id) return;
    try {
      const wi = await fetchWorkItem(id);
      setWorkItem(wi);
    } catch (e: any) {
      setError(e.message);
    }
  };

  useEffect(() => {
    loadWorkItem();
  }, [id]);

  const handleStateChange = async () => {
    if (!id || !newState) return;
    setSaving(true);
    try {
      await updateWorkItemState(id, newState);
      await loadWorkItem();
    } catch (e: any) {
      setError(e.message);
    } finally {
      setSaving(false);
    }
  };

  const handleRcaSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!id) return;
    const required = ['start_time', 'end_time', 'category', 'fix_applied', 'prevention_steps'];
    for (const field of required) {
      if (!rca[field as keyof typeof rca]) {
        setRcaError(`Field ${field} is required`);
        return;
      }
    }
    setSaving(true);
    try {
      await submitRCA(id, rca as RCA);
      await loadWorkItem();
      setRca({ start_time: '', end_time: '', category: '', fix_applied: '', prevention_steps: '' });
    } catch (e: any) {
      setRcaError(e.message);
    } finally {
      setSaving(false);
    }
  };

  if (error) return <div className="incident-detail error">Error: {error}</div>;
  if (!workItem) return <div className="incident-detail">Loading...</div>;

  return (
    <div className="incident-detail">
      <h2>Incident Detail - {workItem.id}</h2>
      <p><strong>Component:</strong> {workItem.component_id}</p>
      <p><strong>State:</strong> {workItem.state}</p>
      <p><strong>Created:</strong> {new Date(workItem.created_at).toLocaleString()}</p>
      <p><strong>Updated:</strong> {new Date(workItem.updated_at).toLocaleString()}</p>

      <div className="state-change">
        <label>Change State:
          <select value={newState} onChange={e => setNewState(e.target.value as WorkItemState)}>
            <option value="">Select...</option>
            <option value="OPEN">OPEN</option>
            <option value="INVESTIGATING">INVESTIGATING</option>
            <option value="RESOLVED">RESOLVED</option>
            <option value="CLOSED">CLOSED</option>
          </select>
        </label>
        <button disabled={!newState || saving} onClick={handleStateChange}>Update State</button>
      </div>

      {workItem.state !== 'CLOSED' && (
        <form className="rca-form" onSubmit={handleRcaSubmit}>
          <h3>Submit RCA</h3>
          {rcaError && <div className="error">{rcaError}</div>}
          <label>Start Time:
            <input type="datetime-local" value={rca.start_time}
              onChange={e => setRca({...rca, start_time: e.target.value})} required />
          </label>
          <label>End Time:
            <input type="datetime-local" value={rca.end_time}
              onChange={e => setRca({...rca, end_time: e.target.value})} required />
          </label>
          <label>Category:
            <input type="text" value={rca.category}
              onChange={e => setRca({...rca, category: e.target.value})} required />
          </label>
          <label>Fix Applied:
            <input type="text" value={rca.fix_applied}
              onChange={e => setRca({...rca, fix_applied: e.target.value})} required />
          </label>
          <label>Prevention Steps:
            <textarea value={rca.prevention_steps}
              onChange={e => setRca({...rca, prevention_steps: e.target.value})} required />
          </label>
          <button type="submit" disabled={saving}>Submit RCA</button>
        </form>
      )}
    </div>
  );
};

export default IncidentDetail;
