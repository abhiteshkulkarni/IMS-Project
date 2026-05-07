import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

interface WorkItem {
  id: string;
  component_id: string;
  state: string;
  signal_ids: string[];
  created_at: string;
  updated_at: string;
  rca_id: string | null;
}

export default function Dashboard() {
  const [items, setItems] = useState<WorkItem[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchItems = async () => {
      try {
        const res = await fetch('/api/workitems');
        if (!res.ok) throw new Error('Failed to fetch');
        const data = await res.json();
        setItems(data);
        setError(null);
      } catch (e: any) {
        setError(e.message);
      }
    };
    fetchItems();
    const id = setInterval(fetchItems, 2000);
    return () => clearInterval(id);
  }, []);

  return (
    <div className="p-8 min-h-screen bg-gray-100">
      <h1 className="mb-6 text-3xl font-bold">Live Incident Feed</h1>
      {error && <p className="mb-4 text-red-500">Error: {error}</p>}
      <div className="grid gap-4">
        {items.map((item) => (
          <Link
            to={`/incident/${item.id}`}
            key={item.id}
            className="block p-4 bg-white rounded shadow transition hover:shadow-lg"
          >
            <div className="flex justify-between items-center">
              <div>
                <h2 className="text-xl font-semibold">{item.component_id}</h2>
                <p className="text-sm text-gray-500">ID: {item.id}</p>
              </div>
              <span
                className={`px-3 py-1 rounded text-white text-sm ${
                  item.state === 'OPEN' ? 'bg-red-500' :
                  item.state === 'INVESTIGATING' ? 'bg-yellow-500' :
                  item.state === 'RESOLVED' ? 'bg-green-500' :
                  'bg-gray-500'
                }`}
              >
                {item.state}
              </span>
            </div>
          </Link>
        ))}
        {items.length === 0 && !error && (
          <p className="text-gray-400">No incidents yet. Send signals to /api/ingest.</p>
        )}
      </div>
    </div>
  );
}
