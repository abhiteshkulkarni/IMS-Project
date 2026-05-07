import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import axios from 'axios';

interface WorkItem {
  id: string;
  component_id: string;
  state: string;
  signal_ids: string[];
  created_at: string;
  updated_at: string;
  rca_id: string | null;
}

interface Signal {
  id: string;
  component_id: string;
  payload: any;
  timestamp: string;
}

export default function IncidentDetail() {
  const { id } = useParams<{ id: string }>();
  const [item, setItem] = useState<WorkItem | null>(null);
  const [signals, setSignals] = useState<Signal[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [newState, setNewState] = useState('');
  const [rca, setRca] = useState({
    start_time: '',
    end_time: '',
    category: '',
    fix_applied: '',
    prevention_steps: '',
  });

  useEffect(() => {
    if (!id) return;
    const fetchData = async () => {
      try {
        const res = await axios.get<WorkItem[]>('/api/workitems');
        const found = res.data.find((wi) => wi.id === id);
        if (!found) throw new Error('Work item not found');
        setItem(found);
        // Fetch signals by IDs (if backend supports, for now placeholder)
        // For demo, just show IDs
        setSignals(found.signal_ids.map((sid) => ({ id: sid, component_id: found.component_id, payload: {}, timestamp: '' })));
        setError(null);
      } catch (e: any) {
        setError(e.message);
      }
    };
    fetchData();
  }, [id]);

  const handleStateChange = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newState || !item) return;
    try {
      const res = await axios.post(`/api/workitems/${id}/state`, { state: newState });
      if (res.status === 200) {
        setItem({ ...item, state: newState });
        setNewState('');
      }
    } catch (e: any) {
      setError(e.response?.data || e.message);
    }
  };

  const handleRcaSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!item) return;
    try {
      const payload = {
        start_time: rca.start_time,
        end_time: rca.end_time,
        category: rca.category,
        fix_applied: rca.fix_applied,
        prevention_steps: rca.prevention_steps,
      };
      const res = await axios.post(`/api/workitems/${id}/rca`, payload);
      if (res.status === 201) {
        alert('RCA submitted successfully');
        // Refresh item to see rca_id
        const refreshed = await axios.get<WorkItem[]>('/api/workitems');
        const updated = refreshed.data.find((wi) => wi.id === id);
        if (updated) setItem(updated);
      }
    } catch (e: any) {
      setError(e.response?.data || e.message);
    }
  };

  if (error) return <div className="p-8 text-red-500">Error: {error}</div>;
  if (!item) return <div className="p-8">Loading...</div>;

  return (
    <div className="min-h-screen bg-gray-100 p-8">
      <Link to="/" className="text-blue-600 hover:underline mb-4 inline-block">← Back to Dashboard</Link>
      <h1 className="text-2xl font-bold mb-2">{item.component_id}</h1>
      <p className="text-gray-600 mb-1">ID: {item.id}</p>
      <p className="text-gray-600 mb-4">State: <span className="font-semibold">{item.state}</span></p>

      <div className="bg-white p-4 rounded shadow mb-6">
        <h2 className="text-xl font-semibold mb-2">Signals ({signals.length})</h2>
        <ul className="list-disc pl-5">
          {signals.map((s) => (
            <li key={s.id} className="text-sm text-gray-700">{s.id}</li>
          ))}
        </ul>
      </div>

      <div className="bg-white p-4 rounded shadow mb-6">
        <h2 className="text-xl font-semibold mb-2">Change State</h2>
        <form onSubmit={handleStateChange} className="flex gap-2 items-end">
          <div>
            <label className="block text-sm mb-1">New State</label>
            <select
              value={newState}
              onChange={(e) => setNewState(e.target.value)}
              className="border rounded px-2 py-1"
            >
              <option value="">Select...</option>
              <option value="OPEN">OPEN</option>
              <option value="INVESTIGATING">INVESTIGATING</option>
              <option value="RESOLVED">RESOLVED</option>
              <option value="CLOSED">CLOSED</option>
            </select>
          </div>
          <button type="submit" className="bg-blue-600 text-white px-4 py-1 rounded">Apply</button>
        </form>
      </div>

      {!item.rca_id && (
        <div className="bg-white p-4 rounded shadow">
          <h2 className="text-xl font-semibold mb-2">Submit RCA</h2>
          <form onSubmit={handleRcaSubmit} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm mb-1">Start Time</label>
              <input type="datetime-local" value={rca.start_time} onChange={(e) => setRca({ ...rca, start_time: e.target.value })} className="border rounded px-2 py-1 w-full" required />
            </div>
            <div>
              <label className="block text-sm mb-1">End Time</label>
              <input type="datetime-local" value={rca.end_time} onChange={(e) => setRca({ ...rca, end_time: e.target.value })} className="border rounded px-2 py-1 w-full" required />
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm mb-1">Category</label>
              <input type="text" value={rca.category} onChange={(e) => setRca({ ...rca, category: e.target.value })} className="border rounded px-2 py-1 w-full" required />
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm mb-1">Fix Applied</label>
              <textarea value={rca.fix_applied} onChange={(e) => setRca({ ...rca, fix_applied: e.target.value })} className="border rounded px-2 py-1 w-full" rows={3} required />
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm mb-1">Prevention Steps</label>
              <textarea value={rca.prevention_steps} onChange={(e) => setRca({ ...rca, prevention_steps: e.target.value })} className="border rounded px-2 py-1 w-full" rows={3} required />
            </div>
            <div className="md:col-span-2">
              <button type="submit" className="bg-green-600 text-white px-4 py-2 rounded">Submit RCA</button>
            </div>
          </form>
        </div>
      )}
      {item.rca_id && (
        <div className="bg-green-50 p-4 rounded shadow">
          <p className="text-green-700">RCA already submitted (ID: {item.rca_id}).</p>
        </div>
      )}
    </div>
  );
}
