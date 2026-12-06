import { Session } from "@nagare-app/dtos";
import { create } from "zustand";

type SessionStore = {
  sessions: Session[];
  setSessions: (sessions: Session[]) => void;
  fetchHistory: () => void;
};

export const useSession = create<SessionStore>()((set) => ({
  sessions: [],
  setSessions: (sessions) => set({ sessions }),
  fetchHistory: () => {},
}));
