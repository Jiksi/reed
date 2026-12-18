import { createFileRoute, useNavigate } from "@tanstack/react-router"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { ChatsPage } from "@/pages/ChatsPage"

export const Route = createFileRoute("/app/_authed/ui/chats")({
  validateSearch: (search: Record<string, unknown>): { chat?: string } => ({
    chat: typeof search.chat === "string" ? search.chat : undefined,
  }),
  component: AppChatsRoute,
})

function AppChatsRoute() {
  const { waStatus, lastEventTick } = useReedWorkspace()
  const { chat } = Route.useSearch()
  const navigate = useNavigate({ from: Route.fullPath })

  return (
    <ChatsPage
      waStatus={waStatus}
      eventTick={lastEventTick}
      urlChat={chat || ""}
      onUrlChatChange={(nextChat) => {
        void navigate({
          search: nextChat ? { chat: nextChat } : {},
          replace: true,
        })
      }}
    />
  )
}
