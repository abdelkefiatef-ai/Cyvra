import React from 'react';

export function Card({ title, children }: { title: string, children: React.ReactNode }) {
  return (
    <div className="bg-white rounded-lg border border-slate-200 shadow-sm p-6 flex flex-col h-full">
      <h3 className="text-sm font-medium text-slate-500 mb-4">{title}</h3>
      <div className="flex-1">
        {children}
      </div>
    </div>
  );
}
