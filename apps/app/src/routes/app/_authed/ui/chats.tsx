import { createFileRoute, useNavigate } from "@tanstack/react-router"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { ChatsPage } from "@/pages/ChatsPage"

export const Route = createFileRoute("/app/_authed/ui/chats")({
  validateSearch: (
    search: Record<string, unknown>
  ): { chat?: string; account?: string; msg?: string } => ({
    chat: typeof search.chat === "string" && search.chat ? search.chat : undefined,
    account: typeof search.account === "string" && search.account ? search.account : undefined,
    msg:
      typeof search.msg === "string" && search.msg
        ? search.msg
        : typeof search.message === "string" && search.message
        ? search.message
        : undefined,
  }),
  component: AppChatsRoute,
})

function AppChatsRoute() {
  const { waStatus, accounts, selectedAccountId, lastEventTick } = useReedWorkspace()
  const { chat, account, msg } = Route.useSearch()
  const navigate = useNavigate({ from: Route.fullPath })

  return (
    <ChatsPage
      waStatus={waStatus}
      accounts={accounts}
      selectedAccountId={selectedAccountId}
      eventTick={lastEventTick}
      urlChat={chat || ""}
      urlAccount={account || ""}
      urlMsg={msg || ""}
      onUrlChatChange={(nextChat, nextAccount, nextMsg) => {
        void navigate({
          search: nextChat
            ? {
                chat: nextChat,
                ...(nextAccount ? { account: nextAccount } : {}),
                ...(nextMsg ? { msg: nextMsg } : {}),
              }
            : {},
          replace: true,
        })
      }}
    />
  )
}
