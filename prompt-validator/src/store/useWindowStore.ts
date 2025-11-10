import { create } from "zustand";
import { RequestStatus } from "../types";
import type { TestWindow, ChatMessage } from "../types";

interface WindowStore {
  windows: TestWindow[];
  windowCounter: number;

  // Ações
  addWindow: (initialUrl?: string) => void;
  removeWindow: (id: string) => void;
  updateWindowTitle: (id: string, title: string) => void;
  updateWindowUrl: (id: string, url: string) => void;
  addMessage: (id: string, message: ChatMessage) => void;
  setWindowStatus: (id: string, status: RequestStatus) => void;
  setWindowError: (id: string, error?: string) => void;
  setAbortController: (id: string, controller?: AbortController) => void;
}

export const useWindowStore = create<WindowStore>((set) => ({
  windows: [],
  windowCounter: 0,

  addWindow: (initialUrl?: string) =>
    set((state) => {
      const newNumber = state.windowCounter + 1;
      const newWindow: TestWindow = {
        id: `window-${Date.now()}-${Math.random()}`,
        title: `Janela #${newNumber}`,
        number: newNumber,
        url: initialUrl || "",
        messages: [],
        status: RequestStatus.Idle,
      };

      return {
        windows: [...state.windows, newWindow],
        windowCounter: newNumber,
      };
    }),

  removeWindow: (id: string) =>
    set((state) => {
      // Cancelar requisição se estiver em andamento
      const window = state.windows.find((w) => w.id === id);
      if (window?.abortController) {
        window.abortController.abort();
      }

      return {
        windows: state.windows.filter((w) => w.id !== id),
      };
    }),

  updateWindowTitle: (id: string, title: string) =>
    set((state) => ({
      windows: state.windows.map((w) => (w.id === id ? { ...w, title } : w)),
    })),

  updateWindowUrl: (id: string, url: string) =>
    set((state) => ({
      windows: state.windows.map((w) => (w.id === id ? { ...w, url } : w)),
    })),

  addMessage: (id: string, message: ChatMessage) =>
    set((state) => ({
      windows: state.windows.map((w) =>
        w.id === id ? { ...w, messages: [...w.messages, message] } : w
      ),
    })),

  setWindowStatus: (id: string, status: RequestStatus) =>
    set((state) => ({
      windows: state.windows.map((w) => (w.id === id ? { ...w, status } : w)),
    })),

  setWindowError: (id: string, error?: string) =>
    set((state) => ({
      windows: state.windows.map((w) => (w.id === id ? { ...w, error } : w)),
    })),

  setAbortController: (id: string, controller?: AbortController) =>
    set((state) => ({
      windows: state.windows.map((w) =>
        w.id === id ? { ...w, abortController: controller } : w
      ),
    })),
}));
