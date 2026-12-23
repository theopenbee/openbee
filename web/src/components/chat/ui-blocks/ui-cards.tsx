import { useState } from "react"
import { useTranslation } from "react-i18next"
import { ExternalLinkIcon } from "lucide-react"
import { Badge } from "@/components/arc/badge/badge"
import { Button } from "@/components/arc/button/button"
import { LinkSafetyDialog } from "@/components/link-safety-dialog"
import type { UiCard, UiCardsBlock } from "@/lib/ui-blocks"
import { cn } from "@/lib/utils"
import { BlockGroup } from "./block-frame"
import { NestedMarkdown } from "./nested-markdown"
import styles from "./ui-blocks.module.css"

function openExternal(url: string) {
  window.open(url, "_blank", "noopener,noreferrer")
}

function CardTile({ card, onOpen }: { card: UiCard; onOpen: (url: string) => void }) {
  const { t } = useTranslation()
  return (
    <article className={cn(styles.tile, "flex min-w-0 flex-col overflow-hidden border border-border bg-surface")}>
      {card.image && (
        <img
          src={card.image}
          alt={card.title}
          loading="lazy"
          referrerPolicy="no-referrer"
          className={cn(styles.media, "block w-full")}
        />
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-1.5 p-3">
        {card.tag && (
          <span className="flex">
            <Badge tone="neutral" size="sm">
              {card.tag}
            </Badge>
          </span>
        )}
        <h5 className="m-0 text-sm font-medium text-foreground">{card.title}</h5>
        {card.subtitle && <p className="m-0 text-xs text-secondary">{card.subtitle}</p>}
        {card.body && <NestedMarkdown className="text-xs">{card.body}</NestedMarkdown>}
        {card.url && (
          <span className="mt-auto flex pt-1">
            <Button type="button" variant="ghost" size="sm" onClick={() => onOpen(card.url!)}>
              <ExternalLinkIcon size={14} strokeWidth={1.75} aria-hidden="true" />
              {t("uiBlock.openLink")}
            </Button>
          </span>
        )}
      </div>
    </article>
  )
}

export function UiCards({ block }: { block: UiCardsBlock }) {
  const { t } = useTranslation()
  const [link, setLink] = useState<string | null>(null)
  return (
    <BlockGroup type="cards" title={block.title} label={t("uiBlock.cards")}>
      <div className={cn(styles.grid, styles.cards)}>
        {block.cards.map((card, index) => (
          <CardTile key={index} card={card} onOpen={setLink} />
        ))}
      </div>
      {link && (
        <LinkSafetyDialog
          url={link}
          isOpen
          onClose={() => setLink(null)}
          onConfirm={() => openExternal(link)}
        />
      )}
    </BlockGroup>
  )
}
