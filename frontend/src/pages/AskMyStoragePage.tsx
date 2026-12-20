import React, { useCallback, useEffect, useState } from 'react';
import {
  AlertTriangle,
  CheckCircle2,
  Cpu,
  MessageSquarePlus,
  SearchCode,
  Send,
  ShieldCheck,
  Sparkles,
  Trash2,
} from 'lucide-react';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/primitives';
import { cn } from '../lib/format';
import { backendService } from '../services/backend';
import type {
  AIConversation,
  AIMessage,
  AIRuntimeStatus,
  UnknownFolderInvestigation,
} from '../types/app';

const SUGGESTED_PROMPTS = [
  'Why is my C drive full?',
  'Which application is consuming the most storage?',
  'Find storage I can recover safely.',
  'What did I clean or reject recently?',
];

export const AskMyStoragePage: React.FC = () => {
  const [status, setStatus] = useState<AIRuntimeStatus | null>(null);
  const [conversations, setConversations] = useState<AIConversation[]>([]);
  const [activeConvID, setActiveConvID] = useState<string>('');
  const [messages, setMessages] = useState<AIMessage[]>([]);
  const [lastMode, setLastMode] = useState<string>('deterministic_offline');
  const [ungrounded, setUngrounded] = useState<string[]>([]);
  const [input, setInput] = useState<string>('');
  const [sending, setSending] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  // Unknown folder investigation tool state
  const [invPath, setInvPath] = useState<string>('');
  const [investigation, setInvestigation] = useState<UnknownFolderInvestigation | null>(null);
  const [investigating, setInvestigating] = useState<boolean>(false);

  const loadBootstrap = useCallback(async () => {
    try {
      const [st, convs] = await Promise.all([
        backendService.getAIStatus(),
        backendService.listAIConversations(),
      ]);
      setStatus(st);
      setConversations(convs);
    } catch {
      // ignore initial errors
    }
  }, []);

  useEffect(() => {
    void loadBootstrap();
  }, [loadBootstrap]);

  const selectConversation = async (id: string) => {
    setActiveConvID(id);
    setUngrounded([]);
    try {
      const msgs = await backendService.getAIConversationMessages(id);
      setMessages(msgs);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };

  const handleNewChat = () => {
    setActiveConvID('');
    setMessages([]);
    setUngrounded([]);
    setError(null);
  };

  const handleClearAll = async () => {
    await backendService.clearAIConversations();
    setConversations([]);
    handleNewChat();
  };

  const handleSend = async (promptText?: string) => {
    const question = (promptText ?? input).trim();
    if (!question || sending) return;
    setSending(true);
    setError(null);
    setInput('');
    setUngrounded([]);

    try {
      const reply = await backendService.askMyStorage(activeConvID, question);
      if (!reply) {
        setError('AI service is unavailable in this environment.');
        return;
      }
      setActiveConvID(reply.conversation_id);
      setLastMode(reply.mode);
      setUngrounded(reply.ungrounded_paths ?? []);
      const msgs = await backendService.getAIConversationMessages(reply.conversation_id);
      setMessages(msgs);
      const convs = await backendService.listAIConversations();
      setConversations(convs);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setSending(false);
    }
  };

  const handleInvestigate = async () => {
    if (!invPath.trim()) return;
    setInvestigating(true);
    try {
      const res = await backendService.investigateFolder(invPath.trim(), 0, 0, {});
      setInvestigation(res);
    } finally {
      setInvestigating(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Ask My Storage</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Local-first storage intelligence grounded strictly in metadata and Personal Storage Memory
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={status?.state === 'ready' ? 'emerald' : 'sky'} className="gap-1">
            <Cpu className="h-3 w-3" />
            {status?.state === 'ready' ? 'Local LLM Ready' : 'Deterministic Offline Mode'}
          </Badge>
          <Badge variant="outline" className="gap-1">
            <ShieldCheck className="h-3 w-3 text-emerald-500" />
            No File Content Uploads
          </Badge>
        </div>
      </div>

      {status && (
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-2.5 text-xs text-slate-600 dark:border-slate-800 dark:bg-slate-900/60 dark:text-slate-300">
          {status.message} • Installed GGUF models: <strong>{status.installed_models_count}</strong>
        </div>
      )}

      {error && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-700 dark:text-rose-300">
          {error}
        </div>
      )}

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-4">
        {/* Conversation Sidebar */}
        <Card className="lg:col-span-1">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="text-sm">Conversations</CardTitle>
              <button
                type="button"
                onClick={handleClearAll}
                className="text-slate-400 hover:text-rose-500 cursor-pointer"
                aria-label="Clear conversations"
                title="Clear all conversations"
              >
                <Trash2 className="h-3.5 w-3.5" />
              </button>
            </div>
            <Button size="sm" variant="secondary" className="mt-2 w-full" onClick={handleNewChat}>
              <MessageSquarePlus className="h-3.5 w-3.5" />
              New Chat
            </Button>
          </CardHeader>
          <CardContent className="space-y-1 text-xs">
            {conversations.length === 0 ? (
              <p className="text-slate-500">No saved conversations yet.</p>
            ) : (
              conversations.map((c) => (
                <button
                  key={c.conversation_id}
                  type="button"
                  onClick={() => void selectConversation(c.conversation_id)}
                  className={cn(
                    'w-full truncate rounded-md px-2.5 py-2 text-left transition-colors cursor-pointer',
                    activeConvID === c.conversation_id
                      ? 'bg-sky-500/15 font-medium text-sky-700 dark:text-sky-300'
                      : 'text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800'
                  )}
                  title={c.title}
                >
                  {c.title}
                </button>
              ))
            )}
          </CardContent>
        </Card>

        {/* Main Chat Panel */}
        <div className="space-y-4 lg:col-span-3">
          <Card className="flex min-h-[420px] flex-col">
            <CardContent className="flex flex-1 flex-col gap-4 p-5">
              {messages.length === 0 ? (
                <div className="flex flex-1 flex-col items-center justify-center space-y-4 text-center">
                  <Sparkles className="h-8 w-8 text-sky-500" />
                  <div>
                    <div className="text-sm font-semibold">Ask about your disk usage, bloat, or history</div>
                    <p className="mt-1 text-xs text-slate-500">
                      Answers cite real scan findings and never execute deletions automatically.
                    </p>
                  </div>
                  <div className="flex flex-wrap justify-center gap-2">
                    {SUGGESTED_PROMPTS.map((prompt) => (
                      <button
                        key={prompt}
                        type="button"
                        onClick={() => void handleSend(prompt)}
                        className="rounded-full border border-slate-300 px-3 py-1.5 text-xs hover:border-sky-500 hover:text-sky-600 dark:border-slate-700 dark:hover:text-sky-300 cursor-pointer"
                      >
                        {prompt}
                      </button>
                    ))}
                  </div>
                </div>
              ) : (
                <div className="flex-1 space-y-3 overflow-y-auto">
                  {messages.map((m) => (
                    <div
                      key={m.message_id}
                      className={cn(
                        'rounded-xl px-4 py-3 text-sm whitespace-pre-wrap',
                        m.role === 'user'
                          ? 'ml-10 bg-sky-600 text-white'
                          : 'mr-6 border border-slate-200 bg-slate-50 text-slate-800 dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-100'
                      )}
                    >
                      {m.content}
                      {m.role === 'assistant' && m.referenced_paths?.length > 0 && (
                        <div className="mt-2.5 flex flex-wrap gap-1.5 border-t border-slate-200 pt-2 dark:border-slate-800">
                          {m.referenced_paths.map((p) => (
                            <Badge key={p} variant="emerald" className="gap-1 font-mono text-[10px]">
                              <CheckCircle2 className="h-2.5 w-2.5" />
                              {p}
                            </Badge>
                          ))}
                        </div>
                      )}
                    </div>
                  ))}
                  {ungrounded.length > 0 && (
                    <div className="rounded-lg border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-700 dark:text-amber-300">
                      <div className="flex items-center gap-1.5 font-semibold">
                        <AlertTriangle className="h-3.5 w-3.5" />
                        Ungrounded Path Warning
                      </div>
                      <div className="mt-1 font-mono text-[11px]">
                        Not verified in current scan data: {ungrounded.join(', ')}
                      </div>
                    </div>
                  )}
                </div>
              )}

              <div className="flex items-center gap-2 border-t border-slate-200 pt-3 dark:border-slate-800">
                <input
                  type="text"
                  placeholder="Ask why your drive is full, top apps, or safe cleanup options..."
                  value={input}
                  onChange={(e) => setInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') void handleSend();
                  }}
                  className="h-9 flex-1 rounded-lg border border-slate-300 bg-transparent px-3 text-sm dark:border-slate-700"
                />
                <Button size="sm" onClick={() => void handleSend()} disabled={sending || !input.trim()}>
                  <Send className="h-3.5 w-3.5" />
                  {sending ? 'Thinking...' : 'Ask'}
                </Button>
              </div>
              {messages.length > 0 && (
                <div className="text-[11px] text-slate-500">
                  Response engine: <span className="font-mono">{lastMode}</span>
                </div>
              )}
            </CardContent>
          </Card>

          {/* Unknown Folder Investigation (FR-016) */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center gap-2 text-sm">
                <SearchCode className="h-4 w-4 text-sky-500" />
                Investigate Unknown Folder
              </CardTitle>
              <CardDescription>
                Analyze an unfamiliar path using metadata only with explicit confidence reporting
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="flex gap-2">
                <input
                  type="text"
                  placeholder="e.g. C:\Users\You\AppData\Local\SomeCache"
                  value={invPath}
                  onChange={(e) => setInvPath(e.target.value)}
                  className="h-8 flex-1 rounded-lg border border-slate-300 bg-transparent px-3 text-xs font-mono dark:border-slate-700"
                />
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={!invPath.trim() || investigating}
                  onClick={() => void handleInvestigate()}
                >
                  {investigating ? 'Checking...' : 'Investigate'}
                </Button>
              </div>

              {investigation && (
                <div className="space-y-2 rounded-lg border border-slate-200 bg-slate-50/70 p-3 text-xs dark:border-slate-800 dark:bg-slate-950/50">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-semibold">{investigation.probable_purpose}</span>
                    <Badge variant={investigation.confidence === 'high' ? 'emerald' : 'amber'}>
                      {investigation.confidence}
                    </Badge>
                  </div>
                  <ul className="space-y-1 text-slate-600 dark:text-slate-300">
                    {investigation.investigation_steps.map((step) => (
                      <li key={step}>• {step}</li>
                    ))}
                  </ul>
                  <div className="text-[11px] text-amber-600 dark:text-amber-400">
                    {investigation.safety_note}
                  </div>
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
};
