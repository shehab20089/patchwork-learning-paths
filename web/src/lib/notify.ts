import { useNoticeStore, type NoticeKind } from "@/stores/useNoticeStore";

const SHOWN_FOR_MS = 6000;

function notify(kind: NoticeKind, message: string) {
  const { show, dismiss } = useNoticeStore.getState();
  const id = show(kind, message);
  setTimeout(() => dismiss(id), SHOWN_FOR_MS);
}

/** The single place the data layer uses to show a message. */
export const notifyError = (message: string) => notify("error", message);
export const notifySuccess = (message: string) => notify("success", message);
