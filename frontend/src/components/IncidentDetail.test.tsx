/** @vitest-environment jsdom */
import { vi, test, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import IncidentDetail from './IncidentDetail';

// Mock CSS module to avoid ESM issues
vi.mock('./IncidentDetail.css', () => ({}));

// Mock the API module
vi.mock('../services/api', () => ({
  fetchWorkItem: vi.fn().mockResolvedValue({
    id: 'test-123',
    component_id: 'test-comp',
    state: 'OPEN',
    signal_ids: [],
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    rca_id: null,
  }),
  updateWorkItemState: vi.fn().mockResolvedValue({}),
  submitRCA: vi.fn().mockResolvedValue({}),
}));

test('renders IncidentDetail component with work item', async () => {
  render(
    <MemoryRouter initialEntries={['/incidents/test-123']}>
      <Routes>
        <Route path="/incidents/:id" element={<IncidentDetail />} />
      </Routes>
    </MemoryRouter>
  );
  const heading = await screen.findByText(/Incident Detail - test-123/i);
  expect(heading).toBeDefined();
});
