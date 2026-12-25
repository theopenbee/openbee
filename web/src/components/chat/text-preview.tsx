import { useState, type ReactNode } from "react"
import { useQuery } from "@tanstack/react-query"
import { Eye, RotateCw } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/arc/button/button"
import { Skeleton } from "@/components/arc/skeleton/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/arc/tabs/tabs"
import { ChatMarkdown } from "@/components/chat-markdown"
import { DownloadLink, MediaViewer, VIEWER_KEEP, VIEWER_LINK, ViewerNotice } from "@/components/media-viewer"
import { FILE_CHIP, FileCategoryIcon } from "@/components/chat/file-chip"
import { api } from "@/lib/api"
import { HTML_PREVIEW_SANDBOX, htmlPreviewDocument } from "@/lib/html-preview"
import { attachmentName, mediaUrl } from "@/lib/chat-format"
import {
  codeLanguage,
  fenceCode,
  readTextPreview,
  RENDER_LIMIT,
  type PreviewKind,
} from "@/lib/text-preview"
import { basename } from "@/lib/utils"

const PREVIEW_CONTROLS = { table: { fullscreen: false } }

function PlainText({ text }: { text: string }) {
  return (
    <pre className="m-0 whitespace-pre-wrap break-words font-mono text-xs leading-relaxed text-foreground">
      {text}
    </pre>
  )
}

const SOURCE_FRAME = "mx-auto w-full max-w-4xl rounded-surface border border-border bg-surface p-6 shadow-floating"

type HtmlView = "preview" | "source"

function HtmlTabs({ filename, html, source }: { filename: string; html: string; source: ReactNode }) {
  const { t } = useTranslation()
  const [view, setView] = useState<HtmlView>("preview")
  return (
    <Tabs
      value={view}
      onValueChange={(value) => setView(value as HtmlView)}
      className="flex min-h-0 flex-1 flex-col items-center px-4 pb-8 sm:px-12"
    >
      <TabsList {...VIEWER_KEEP} aria-label={t("chat.htmlView")}>
        <TabsTrigger value="preview">{t("chat.htmlPreview")}</TabsTrigger>
        <TabsTrigger value="source">{t("chat.htmlSource")}</TabsTrigger>
      </TabsList>
      <TabsContent
        value="preview"
        forceMount
        className="min-h-0 w-full max-w-6xl flex-1 data-[state=inactive]:hidden"
      >
        <div
          {...VIEWER_KEEP}
          className="h-full overflow-hidden rounded-surface border border-border shadow-floating"
        >
          <iframe
            title={filename}
            sandbox={HTML_PREVIEW_SANDBOX}
            srcDoc={htmlPreviewDocument(html)}
            className="block h-full w-full border-0 bg-[Canvas] [color-scheme:light]"
          />
        </div>
      </TabsContent>
      <TabsContent
        value="source"
        forceMount
        className="min-h-0 w-full flex-1 overflow-y-auto data-[state=inactive]:hidden"
      >
        {view === "source" && (
          <div {...VIEWER_KEEP} className={SOURCE_FRAME}>
            {source}
          </div>
        )}
      </TabsContent>
    </Tabs>
  )
}

export function TextPreview({ mediaPath, kind }: { mediaPath: string; kind: PreviewKind }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const stored = basename(mediaPath)
  const filename = attachmentName(mediaPath)
  const url = mediaUrl(mediaPath)
  const preview = useQuery({
    queryKey: ["media-preview", stored],
    queryFn: async ({ signal }) => readTextPreview(await api.chat.media(stored, signal)),
    enabled: open,
    staleTime: Infinity,
    retry: false,
  })

  const download = <DownloadLink url={url} filename={filename} className={VIEWER_LINK} />

  let body: ReactNode
  if (preview.isPending) {
    body = <Skeleton lines={6} label={t("chat.previewLoading")} />
  } else if (preview.isError) {
    body = (
      <ViewerNotice
        title={t("chat.previewFailedTitle")}
        description={t("chat.previewFailed")}
        action={
          <Button variant="secondary" onClick={() => preview.refetch()}>
            <RotateCw size={16} strokeWidth={1.75} aria-hidden="true" />
            {t("common.retry")}
          </Button>
        }
      />
    )
  } else if (preview.data.status === "too-large") {
    body = <ViewerNotice title={t("chat.previewTooLargeTitle")} description={t("chat.previewTooLarge")} action={download} />
  } else if (preview.data.status === "unsupported") {
    body = <ViewerNotice title={t("chat.previewUnsupportedTitle")} description={t("chat.previewUnsupported")} action={download} />
  } else if (preview.data.text.trim() === "") {
    body = <p className="text-sm text-secondary">{t("chat.previewEmpty")}</p>
  } else if (kind !== "text" && preview.data.text.length <= RENDER_LIMIT) {
    const source = kind === "markdown" ? preview.data.text : fenceCode(preview.data.text, codeLanguage(mediaPath))
    body = <ChatMarkdown controls={PREVIEW_CONTROLS}>{source}</ChatMarkdown>
  } else {
    body = <PlainText text={preview.data.text} />
  }

  const html = kind === "html" && preview.data?.status === "ready" && preview.data.text.trim() !== ""
    ? preview.data.text
    : null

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
      action={download}
    >
      {html !== null ? (
        <HtmlTabs filename={filename} html={html} source={body} />
      ) : (
        <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-8 sm:px-12">
          <div {...VIEWER_KEEP} className={SOURCE_FRAME}>
            {body}
          </div>
        </div>
      )}
    </MediaViewer>
  )
}
