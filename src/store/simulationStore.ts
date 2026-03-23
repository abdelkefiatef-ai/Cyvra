import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { Asset, Conflict, Overview, Fact } from '../lib/api';

interface SimulationState {
  isSimulated: boolean;
  assets: Asset[];
  conflicts: Conflict[];
  overview: Overview | null;
  facts: Fact[];
  setSimulationData: (data: { assets: Asset[], conflicts: Conflict[], overview: Overview, facts: Fact[] }) => void;
  resetSimulation: () => void;
}

export const useSimulationStore = create<SimulationState>()(
  persist(
    (set) => ({
      isSimulated: false,
      assets: [],
      conflicts: [],
      overview: null,
      facts: [],
      setSimulationData: (data) => set({ ...data, isSimulated: true }),
      resetSimulation: () => set({ isSimulated: false, assets: [], conflicts: [], overview: null, facts: [] }),
    }),
    {
      name: 'cyvra-simulation-storage',
    }
  )
);
