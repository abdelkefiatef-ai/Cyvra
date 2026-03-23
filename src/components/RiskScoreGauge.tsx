import React from 'react';

export function RiskScoreGauge({ score }: { score: number }) {
  // Mock gauge for MVP
  return (
    <div className="flex flex-col items-center justify-center h-full">
      <div className="relative w-32 h-32 flex items-center justify-center rounded-full border-8 border-orange-500">
        <span className="text-4xl font-bold text-slate-800">{score.toFixed(0)}</span>
      </div>
      <span className="mt-4 text-sm font-medium text-orange-600">High Risk</span>
    </div>
  );
}
