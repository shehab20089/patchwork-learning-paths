import { create } from "zustand";

export type NoticeKind = "error" | "success";
export type Notice = { id: number; kind: NoticeKind; text: string };

type NoticeState = {
  notices: Notice[];
  nextId: number;
  show: (kind: NoticeKind, text: string) => number;
  dismiss: (id: number) => void;
};

/** The notices on screen. The Toaster component draws them. */
export const useNoticeStore = create<NoticeState>()((set, get) => ({
  notices: [],
  nextId: 1,
  show: (kind, text) => {
    const id = get().nextId;
    set((state) => ({ nextId: id + 1, notices: [...state.notices, { id, kind, text }] }));
    return id;
  },
  dismiss: (id) => set((state) => ({ notices: state.notices.filter((n) => n.id !== id) })),
}));
