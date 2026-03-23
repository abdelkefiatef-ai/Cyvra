import React from 'react';
import { Asset } from '../lib/api';

export function AssetMap({ assets }: { assets: Asset[] }) {
  if (!assets || assets.length === 0) {
    return <div className="text-slate-500 text-sm">No asset data available.</div>;
  }

  return (
    <div className="h-64 flex items-center justify-center bg-slate-50 rounded-md border border-slate-100">
      <span className="text-slate-400 text-sm">Asset Map Visualization (MVP)</span>
    </div>
  );
}
