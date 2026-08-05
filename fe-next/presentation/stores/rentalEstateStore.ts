import { RentalEstate } from '@/domain/entities/rental_estate';
import { create } from 'zustand';

interface RentalEstateState {
  selectedEstate: RentalEstate | null;
  setSelectedEstate: (estate: RentalEstate | null) => void;
}

export const useRentalEstateStore = create<RentalEstateState>((set) => ({
  selectedEstate: null,
  setSelectedEstate: (estate) => set({ selectedEstate: estate }),
}));
