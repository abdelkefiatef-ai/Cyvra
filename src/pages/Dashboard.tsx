import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../lib/api';
import { Card } from '../components/Card';
import { RiskScoreGauge } from '../components/RiskScoreGauge';
import { ConflictTable } from '../components/ConflictTable';
import { AssetMap } from '../components/AssetMap';
import { TrendChart } from '../components/TrendChart';
import { AlertBanner } from '../components/AlertBanner';

export function Dashboard() {
  const { data: overview, isLoading: overviewLoading } = useQuery({
    queryKey: ['overview'],
    queryFn: () => api.getOverview(),
  });

  const { data: conflicts, isLoading: conflictsLoading } = useQuery({
    queryKey: ['conflicts'],
    queryFn: () => api.getConflicts(),
  });

  const { data: assets, isLoading: assetsLoading } = useQuery({
    queryKey: ['assets'],
    queryFn: () => api.getAssets(),
  });

  if (overviewLoading || conflictsLoading || assetsLoading) {
    return (
      <div className="flex items-center justify-center h-screen">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  const criticalConflicts = conflicts?.filter(c => c.risk_score >= 0.8) || [];
  const verifiedAssets = assets?.filter(a => a.verification_status === 'VERIFIED') || [];

  return (
    <div className="p-6 space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-2xl font-bold text-gray-900">Security Posture Overview</h1>
        <span className="text-sm text-gray-500">
          Last updated: {new Date().toLocaleString()}
        </span>
      </div>

      {/* Critical Alerts */}
      {criticalConflicts.length > 0 && (
        <AlertBanner
          type="critical"
          title={`${criticalConflicts.length} Critical Conflicts Detected`}
          message="Immediate attention required for Ghost Policies"
        />
      )}

      {/* Key Metrics */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        <Card title="Overall Risk Score">
          <RiskScoreGauge score={overview?.risk_score || 0} />
        </Card>

        <Card title="Assets Monitored">
          <div className="text-3xl font-bold text-gray-900">
            {assets?.length || 0}
          </div>
          <div className="text-sm text-green-600">
            {verifiedAssets.length} verified
          </div>
        </Card>

        <Card title="Active Conflicts">
          <div className="text-3xl font-bold text-gray-900">
            {conflicts?.length || 0}
          </div>
          <div className="text-sm text-red-600">
            {criticalConflicts.length} critical
          </div>
        </Card>

        <Card title="Remediation Progress">
          <div className="text-3xl font-bold text-gray-900">
            {overview?.remediation_complete || 0}%
          </div>
          <div className="text-sm text-blue-600">
            This sprint
          </div>
        </Card>
      </div>

      {/* Charts and Tables */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card title="Risk Trend (30 Days)">
          <TrendChart data={overview?.trend_data || []} />
        </Card>

        <Card title="Asset Distribution">
          <AssetMap assets={assets || []} />
        </Card>
      </div>

      {/* Critical Conflicts Table */}
      <Card title="Critical Conflicts Requiring Attention">
        <ConflictTable conflicts={criticalConflicts} />
      </Card>
    </div>
  );
}
