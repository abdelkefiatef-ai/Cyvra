import React from 'react';
import { Conflict } from '../lib/api';

export function ConflictTable({ conflicts }: { conflicts: Conflict[] }) {
  if (!conflicts || conflicts.length === 0) {
    return <div className="text-slate-500 text-sm">No critical conflicts.</div>;
  }

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm text-left">
        <thead className="text-xs text-slate-500 uppercase bg-slate-50 border-b border-slate-200">
          <tr>
            <th className="px-4 py-3 font-medium">Asset</th>
            <th className="px-4 py-3 font-medium">Control</th>
            <th className="px-4 py-3 font-medium">Type</th>
            <th className="px-4 py-3 font-medium">Risk</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {conflicts.map((c) => (
            <tr key={c.id} className="hover:bg-slate-50 transition-colors">
              <td className="px-4 py-3 font-medium text-slate-800">{c.asset_id}</td>
              <td className="px-4 py-3 text-slate-600">{c.control_id}</td>
              <td className="px-4 py-3 text-slate-600">{c.conflict_type}</td>
              <td className="px-4 py-3">
                <span className="px-2 py-1 rounded-full text-xs font-medium bg-red-100 text-red-700">
                  {c.risk_score.toFixed(2)}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
