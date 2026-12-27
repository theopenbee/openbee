import { useState, type ReactNode, type SyntheticEvent } from "react"
import { Eye, FileAudio, LoaderCircleIcon, Play, RotateCw } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/arc/button/button"
import { DownloadLink, MediaViewer, VIEWER_KEEP, VIEWER_LINK, ViewerNotice } from "@/components/media-viewer"
import { FILE_CHIP, FileCategoryIcon } from "@/components/chat/file-chip"
import { attachmentName, mediaUrl } from "@/lib/chat-format"
import { mediaFailure, reachable, type MediaFailure, type PlayableKind } from "@/lib/media-preview"
import { cn } from "@/lib/utils"

type PlayerState = "loading" | "ready" | MediaFailure

const CARD = "w-full max-w-lg rounded-surface border border-border bg-surface p-6 shadow-floating"

function Stage({ children }: { children: ReactNode }) {
  return <div className="relative flex min-h-0 flex-1 items-center justify-center px-4 pb-8 sm:px-12">{children}</div>
}

function MediaPlayer({
  url,
  kind,
  filename,
  download,
}: {
  url: string
  kind: PlayableKind
  filename: string
  download: ReactNode
}) {
  const { t } = useTranslation()
  const [attempt, setAttempt] = useState(0)
  const [state, setState] = useState<PlayerState>("loading")

  const retry = () => {
    setState("loading")
    setAttempt((n) => n + 1)
  }
  const onLoadedMetadata = (e: SyntheticEvent<HTMLMediaElement>) => {
    const pictureless = e.currentTarget instanceof HTMLVideoElement && e.currentTarget.videoWidth === 0
    setState(pictureless ? "unsupported" : "ready")
  }
  const onError = async (e: SyntheticEvent<HTMLMediaElement>) => {
    const failure = mediaFailure(e.currentTarget.error)
    setState(failure === "unsupported" && !(await reachable(url)) ? "network" : failure)
  }

  if (state === "unsupported" || state === "network") {
    return (
      <Stage>
        <div {...VIEWER_KEEP} className={CARD}>
          {state === "unsupported" ? (
            <ViewerNotice
              title={t("chat.previewUnsupportedTitle")}
              description={t("chat.mediaUnsupported")}
              action={download}
            />
          ) : (
            <ViewerNotice
              title={t("chat.previewFailedTitle")}
              description={t("chat.previewFailed")}
              action={
                <Button variant="secondary" onClick={retry}>
                  <RotateCw size={16} strokeWidth={1.75} aria-hidden="true" />
                  {t("common.retry")}
                </Button>
              }
            />
          )}
        </div>
      </Stage>
    )
  }

  if (kind === "audio") {
    return (
      <Stage>
        <div {...VIEWER_KEEP} className={cn(CARD, "flex items-center gap-4")}>
          <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-surface-muted text-secondary">
            <FileAudio size={20} strokeWidth={1.75} aria-hidden="true" />
          </span>
          <audio
            key={attempt}
            src={url}
            controls
            autoPlay
            aria-label={filename}
            onLoadedMetadata={onLoadedMetadata}
            onError={onError}
            className="block min-w-0 flex-1"
          />
        </div>
      </Stage>
    )
  }

  return (
    <Stage>
      {state === "loading" && (
        <div role="status" aria-label={t("chat.mediaLoading")} className="absolute inset-0 flex items-center justify-center">
          <LoaderCircleIcon size={24} strokeWidth={1.75} className="animate-spin text-secondary" aria-hidden="true" />
        </div>
      )}
      <video
        {...VIEWER_KEEP}
        key={attempt}
        src={url}
        controls
        autoPlay
        playsInline
        aria-label={filename}
        onLoadedMetadata={onLoadedMetadata}
        onError={onError}
        className={cn(
          "block max-h-full max-w-full rounded-panel border border-border bg-surface shadow-floating",
          state === "loading" && "invisible"
        )}
      />
    </Stage>
  )
}

export function MediaPreview({ mediaPath, kind }: { mediaPath: string; kind: PlayableKind }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const filename = attachmentName(mediaPath)
  const url = mediaUrl(mediaPath)
  const download = <DownloadLink url={url} filename={filename} className={VIEWER_LINK} />

  return (
    <MediaViewer
      open={open}
      onOpenChange={setOpen}
      title={filename}
      closeLabel={t("chat.closePreview")}
      trigger={
        <button type="button" aria-label={t("chat.playMedia", { name: filename })} className={FILE_CHIP}>
          <FileCategoryIcon filePath={mediaPath} className="text-secondary" />
          <span className="min-w-0 truncate">{filename}</span>
          <Play size={16} strokeWidth={1.75} aria-hidden="true" className="shrink-0 text-muted" />
        </button>
      }
      action={download}
    >
      <MediaPlayer url={url} kind={kind} filename={filename} download={download} />
    </MediaViewer>
  )
}

export function FilePreview({ mediaPath }: { mediaPath: string }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const filename = attachmentName(mediaPath)
  const download = <DownloadLink url={mediaUrl(mediaPath)} filename={filename} className={VIEWER_LINK} />

  return (
    <MediaViewer
      open={open}
      onOpenChange={setOpen}
      title={filename}
      closeLabel={t("chat.closePreview")}
      trigger={
        <button type="button" aria-label={t("chat.previewFile", { name: filename })} className={FILE_CHIP}>
          <FileCategoryIcon filePath={mediaPath} className="text-secondary" />
          <span className="min-w-0 truncate">{filename}</span>
          <Eye size={16} strokeWidth={1.75} aria-hidden="true" className="shrink-0 text-muted" />
        </button>
      }
      action={null}
    >
      <Stage>
        <div {...VIEWER_KEEP} className={CARD}>
          <ViewerNotice
            title={t("chat.previewUnsupportedTitle")}
            description={t("chat.previewUnsupportedType")}
            action={download}
          />
        </div>
      </Stage>
    </MediaViewer>
  )
}
