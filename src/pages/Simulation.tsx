import React, { useState } from 'react';
import { Upload, FileJson, FileText, CheckCircle, AlertCircle } from 'lucide-react';
import toast from 'react-hot-toast';
import { useSimulationStore } from '../store/simulationStore';
import { Asset, Conflict, Fact, Overview } from '../lib/api';

interface SimulationFile {
  id: string;
  name: string;
  pillar: string;
  purpose: string;
  type: 'json' | 'csv';
  status: 'pending' | 'uploaded' | 'error';
  data?: any;
}

const REQUIRED_FILES: SimulationFile[] = [
  {
    id: 'edr_policy',
    name: 'crowdstrike_policy_export.json',
    pillar: 'Reported (EDR/MDM)',
    purpose: 'EDR policy configuration showing audit vs. prevent modes.',
    type: 'json',
    status: 'pending'
  },
  {
    id: 'gpo_export',
    name: 'gpo_export.csv',
    pillar: 'Intent (GPO/Registry)',
    purpose: 'Group Policy settings showing intended security configuration.',
    type: 'csv',
    status: 'pending'
  },
  {
    id: 'gpo_drift',
    name: 'gpo_drift_report.json',
    pillar: 'Intent vs. Reality Gap',
    purpose: 'Shows where GPO intent doesn\'t match actual registry state.',
    type: 'json',
    status: 'pending'
  },
  {
    id: 'network_handshake',
    name: 'handshake_results.json',
    pillar: 'Observed (Network Handshake)',
    purpose: 'Active protocol interrogation results showing actual enforcement.',
    type: 'json',
    status: 'pending'
  },
  {
    id: 'ad_export',
    name: 'ad_export.csv',
    pillar: 'Identity (AD/Okta/Auth Logs)',
    purpose: 'Active Directory users, groups, and memberships for tiering analysis.',
    type: 'csv',
    status: 'pending'
  },
  {
    id: 'tiering_violations',
    name: 'tiering_violations.json',
    pillar: 'Identity (AD/Okta/Auth Logs)',
    purpose: 'Detected Microsoft Tiering Model violations.',
    type: 'json',
    status: 'pending'
  },
  {
    id: 'traffic_analysis',
    name: 'traffic_analysis.json',
    pillar: 'Behavioral (NetFlow/VPC Logs)',
    purpose: 'Network traffic patterns showing lateral movement paths.',
    type: 'json',
    status: 'pending'
  },
  {
    id: 'unified_facts',
    name: 'unified_facts.json',
    pillar: 'All 5 Pillars Combined',
    purpose: 'Pre-processed facts ready for Cyvra Graph ingestion.',
    type: 'json',
    status: 'pending'
  }
];

export function Simulation() {
  const [files, setFiles] = useState<SimulationFile[]>(REQUIRED_FILES);
  const [isProcessing, setIsProcessing] = useState(false);
  const setSimulationData = useSimulationStore(state => state.setSimulationData);

  const handleFileUpload = (id: string, event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (e) => {
      try {
        const content = e.target?.result as string;
        let parsedData: any = content;
        
        if (file.name.endsWith('.json')) {
          parsedData = JSON.parse(content);
        } else if (file.name.endsWith('.csv')) {
          // Basic CSV parsing
          const lines = content.split('\n').filter(l => l.trim());
          const headers = lines[0].split(',').map(h => h.trim());
          parsedData = lines.slice(1).map(line => {
            const values = line.split(',');
            return headers.reduce((obj, header, i) => {
              obj[header] = values[i]?.trim();
              return obj;
            }, {} as any);
          });
        }
        
        setFiles(prev => prev.map(f => 
          f.id === id ? { ...f, status: 'uploaded', data: parsedData } : f
        ));
        toast.success(`Successfully loaded ${file.name}`);
      } catch (error) {
        setFiles(prev => prev.map(f => 
          f.id === id ? { ...f, status: 'error' } : f
        ));
        toast.error(`Invalid file format for ${file.name}`);
      }
    };
    reader.readAsText(file);
  };

  const handleRunSimulation = () => {
    const uploadedCount = files.filter(f => f.status === 'uploaded').length;
    if (uploadedCount === 0) {
      toast.error('Please upload at least one file to run the simulation.');
      return;
    }

    setIsProcessing(true);
    toast.loading('Ingesting data into Cyvra Graph...', { id: 'sim' });

    setTimeout(() => {
      // Process uploaded data to populate store
      const assetsMap = new Map<string, Asset>();
      const conflicts: Conflict[] = [];
      const facts: Fact[] = [];

      // 1. Process AD Export for base assets
      const adExport = files.find(f => f.id === 'ad_export')?.data;
      if (adExport && Array.isArray(adExport)) {
        adExport.forEach((row: any) => {
          if (row.ObjectType === 'Computer') {
            assetsMap.set(row.Name, {
              id: row.Name,
              hostname: row.Name,
              asset_type: row.Member_Of?.includes('Domain Controllers') ? 'Domain Controller' : 
                          row.Member_Of?.includes('Servers') ? 'Server' : 'Workstation',
              tier: parseInt(row.Privilege_Level?.replace('Tier', '') || '2'),
              verification_status: 'VERIFIED',
              fact_count: 0,
              conflict_count: 0
            });
          }
        });
      }

      // 2. Process Unified Facts
      const unifiedFacts = files.find(f => f.id === 'unified_facts')?.data;
      if (unifiedFacts?.facts) {
        unifiedFacts.facts.forEach((f: any, index: number) => {
          facts.push({
            id: `fact-${index}`,
            asset_id: f.asset_id,
            control_id: f.control_id,
            observed_state: f.observed_state,
            confidence_score: f.confidence_score,
            confidence_level: f.confidence_score > 0.9 ? 'VERIFIED' : 'HIGH',
            verification_method: f.verification_method,
            source_system: f.source_system,
            limitation_flag: f.limitation_flag,
            limitation_text: f.limitation_text,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          });
          
          if (assetsMap.has(f.asset_id)) {
            const asset = assetsMap.get(f.asset_id)!;
            asset.fact_count += 1;
          } else {
            assetsMap.set(f.asset_id, {
              id: f.asset_id,
              hostname: f.asset_id,
              asset_type: 'Unknown',
              tier: 2,
              verification_status: 'UNVERIFIED',
              fact_count: 1,
              conflict_count: 0
            });
          }
        });
      }

      // 3. Process GPO Drift for conflicts
      const gpoDrift = files.find(f => f.id === 'gpo_drift')?.data;
      if (gpoDrift?.drift_findings) {
        gpoDrift.drift_findings.forEach((d: any, index: number) => {
          if (d.drift_status === 'DRIFTED') {
            conflicts.push({
              id: `conf-drift-${index}`,
              asset_id: d.asset_id,
              control_id: d.gpo_name,
              conflict_type: 'INTENT_VS_REALITY',
              source_a: 'GPO (Intent)',
              state_a: String(d.intended_value),
              confidence_a: 1.0,
              source_b: 'Registry (Reality)',
              state_b: String(d.actual_value),
              confidence_b: 0.95,
              risk_score: d.risk_level === 'CRITICAL' ? 0.9 : d.risk_level === 'HIGH' ? 0.7 : 0.4,
              requires_review: true,
              created_at: new Date().toISOString()
            });
            
            if (assetsMap.has(d.asset_id)) {
              assetsMap.get(d.asset_id)!.conflict_count += 1;
            }
          }
        });
      }

      // 4. Process Tiering Violations for conflicts
      const tieringVio = files.find(f => f.id === 'tiering_violations')?.data;
      if (tieringVio?.violations) {
        tieringVio.violations.forEach((v: any, index: number) => {
          conflicts.push({
            id: `conf-tier-${index}`,
            asset_id: v.asset || v.user,
            control_id: 'TIERING_MODEL',
            conflict_type: 'IDENTITY_VIOLATION',
            source_a: 'AD Policy',
            state_a: `Tier ${v.asset_tier} Only`,
            confidence_a: 1.0,
            source_b: 'Auth Logs',
            state_b: `Tier ${v.user_tier} Access`,
            confidence_b: 0.99,
            risk_score: v.severity === 'CRITICAL' ? 0.95 : 0.8,
            requires_review: true,
            created_at: v.timestamp
          });
          
          if (v.asset && assetsMap.has(v.asset)) {
            assetsMap.get(v.asset)!.conflict_count += 1;
          }
        });
      }

      const assetsList = Array.from(assetsMap.values());
      const criticalCount = conflicts.filter(c => c.risk_score >= 0.8).length;
      const avgRisk = conflicts.length > 0 
        ? conflicts.reduce((acc, c) => acc + c.risk_score, 0) / conflicts.length 
        : 0;

      const overview: Overview = {
        risk_score: Math.round(avgRisk * 100),
        total_assets: assetsList.length,
        total_conflicts: conflicts.length,
        critical_conflicts: criticalCount,
        remediation_complete: 15,
        trend_data: [
          { date: 'Mon', score: 45 },
          { date: 'Tue', score: 52 },
          { date: 'Wed', score: 48 },
          { date: 'Thu', score: 61 },
          { date: 'Fri', score: 59 },
          { date: 'Sat', score: Math.round(avgRisk * 100) },
        ]
      };

      setSimulationData({
        assets: assetsList,
        conflicts,
        overview,
        facts
      });

      toast.success('Simulation complete! Data ingested successfully.', { id: 'sim' });
      setIsProcessing(false);
      
      // Force a reload of the queries by window dispatch or just let React Query refetch
      // Since we updated the store, the next fetch will get the new data.
      // We can invalidate queries if we had the queryClient here, but let's just reload for simplicity
      setTimeout(() => {
        window.location.href = '/';
      }, 1000);
      
    }, 1500);
  };

  return (
    <div className="p-6 max-w-7xl mx-auto">
      <div className="flex justify-between items-center mb-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Data Simulation</h1>
          <p className="text-gray-500 mt-1">Upload raw telemetry data to simulate platform ingestion and analysis.</p>
        </div>
        <button
          onClick={handleRunSimulation}
          disabled={isProcessing}
          className="bg-[#00558f] hover:bg-[#004070] text-white px-6 py-2 rounded-md font-medium transition-colors disabled:opacity-50 flex items-center gap-2"
        >
          {isProcessing ? (
            <span className="animate-pulse">Processing...</span>
          ) : (
            <>
              <Upload className="w-4 h-4" />
              Run Simulation
            </>
          )}
        </button>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {files.map((file) => (
          <div key={file.id} className="bg-white rounded-lg border border-slate-200 shadow-sm p-5 flex flex-col">
            <div className="flex justify-between items-start mb-4">
              <div className="flex items-center gap-3">
                <div className={`p-2 rounded-md ${file.type === 'json' ? 'bg-blue-50 text-blue-600' : 'bg-green-50 text-green-600'}`}>
                  {file.type === 'json' ? <FileJson className="w-5 h-5" /> : <FileText className="w-5 h-5" />}
                </div>
                <div>
                  <h3 className="font-medium text-slate-800 text-sm truncate max-w-[200px]" title={file.name}>
                    {file.name}
                  </h3>
                  <span className="text-xs font-medium text-slate-500 uppercase">{file.type}</span>
                </div>
              </div>
              {file.status === 'uploaded' && <CheckCircle className="w-5 h-5 text-green-500" />}
              {file.status === 'error' && <AlertCircle className="w-5 h-5 text-red-500" />}
            </div>
            
            <div className="flex-1 mb-4">
              <div className="mb-2">
                <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">Pillar</span>
                <p className="text-sm text-slate-700">{file.pillar}</p>
              </div>
              <div>
                <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">Purpose</span>
                <p className="text-sm text-slate-600 line-clamp-2" title={file.purpose}>{file.purpose}</p>
              </div>
            </div>

            <div className="mt-auto pt-4 border-t border-slate-100">
              <label className="cursor-pointer flex items-center justify-center w-full py-2 px-4 border border-dashed border-slate-300 rounded-md hover:bg-slate-50 transition-colors">
                <span className="text-sm font-medium text-slate-600">
                  {file.status === 'uploaded' ? 'Replace File' : 'Upload File'}
                </span>
                <input
                  type="file"
                  accept={file.type === 'json' ? '.json' : '.csv'}
                  className="hidden"
                  onChange={(e) => handleFileUpload(file.id, e)}
                />
              </label>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
