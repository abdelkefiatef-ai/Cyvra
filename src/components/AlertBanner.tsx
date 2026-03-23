import React from 'react';
import { AlertTriangle } from 'lucide-react';

export function AlertBanner({ type, title, message }: { type: string, title: string, message: string }) {
  return (
    <div className={`p-4 rounded-md flex items-start gap-3 ${type === 'critical' ? 'bg-red-50 border border-red-200' : 'bg-orange-50 border border-orange-200'}`}>
      <AlertTriangle className={`w-5 h-5 ${type === 'critical' ? 'text-red-600' : 'text-orange-600'}`} />
      <div>
        <h3 className={`text-sm font-medium ${type === 'critical' ? 'text-red-800' : 'text-orange-800'}`}>{title}</h3>
        <p className={`text-sm mt-1 ${type === 'critical' ? 'text-red-700' : 'text-orange-700'}`}>{message}</p>
      </div>
    </div>
  );
}
