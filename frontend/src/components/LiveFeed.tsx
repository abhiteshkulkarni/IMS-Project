import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { fetchWorkItems } from '../services/api';
import { WorkItem } from '../types';
import './LiveFeed.css';

const LiveFeed: React.FC = () => {
  const [items, setItems] = useState<WorkItem[]>([]);
  const [error, setError] = useState<string | null>(null);

  const loadItems = async () => {
    try {
      const data = await fetchWorkItems();
      setItems(data);
    } catch (e: any) {
      setError(e.message);
    }
  };

  useEffect(() => {
    loadItems();
    const interval = setInterval(loadItems, 5000);
    return () => clearInterval(interval);
  }, []);

  if (error) {
    return <div className="live-feed error">Error loading incidents: {error}</div>;
  }

  return (
    <div className="live-feed">
      <h2>Incidents</h2>
      {items.length === 0 ? (
        <p>No incidents yet. Send 100+ signals for the same component to create one.</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Component</th>
              <th>State</th>
              <th>Created</th>
              <th>Signals</th>
            </tr>
          </thead>
          <tbody>
            {items.map(item => (
              <tr key={item.id}>
                <td><Link to={`/incident/${item.id}`}>{item.id}</Link></td>
                <td>{item.component_id}</td>
                <td>{item.state}</td>
                <td>{new Date(item.created_at).toLocaleString()}</td>
                <td>{item.signal_ids?.length || 0}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
};

export default LiveFeed;
