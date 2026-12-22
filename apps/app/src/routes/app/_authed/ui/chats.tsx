import { createFileRoute, useNavigate } from "@tanstack/react-router"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { ChatsPage } from "@/pages/ChatsPage"

export const Route = createFileRoute("/app/_authed/ui/chats")({
  validateSearch: (search: Record<string, unknown>): { chat?: string; account?: string } => ({
    chat: typeof search.chat === "string" ? search.chat : undefined,
    account: typeof search.account === "string" ? search.account : undefined,
  }),
  component: AppChatsRoute,
})

function AppChatsRoute() {
  const { waStatus, accounts, selectedAccountId, lastEventTick } = useReedWorkspace()
  const { chat, account } = Route.useSearch()
  const navigate = useNavigate({ from: Route.fullPath })

  return (
    <ChatsPage
      waStatus={waStatus}
      accounts={accounts}
      selectedAccountId={selectedAccountId}
      eventTick={lastEventTick}
      urlChat={chat || ""}
      urlAccount={account || ""}
      onUrlChatChange={(nextChat, nextAccount) => {
        void navigate({
          search: nextChat
            ? { chat: nextChat, ...(nextAccount ? { account: nextAccount } : {}) }
            : {},
          replace: true,
        })
      }}
    />
  )
}
