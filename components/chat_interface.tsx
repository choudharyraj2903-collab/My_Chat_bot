"use client";

import { useState, useEffect, useRef } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { api, User, ChatSession, Message } from "@/lib/api";

interface ChatInterfaceProps {
  user: User;
}

export default function ChatInterface({ user }: ChatInterfaceProps) {
  const [sessions, setSessions] = useState<ChatSession[]>([]);
  const [currentSession, setCurrentSession] = useState<ChatSession | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [newMessage, setNewMessage] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [isCreatingSession, setIsCreatingSession] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    loadSessions();
  }, []);

  useEffect(() => {
    if (currentSession) {
      loadMessages(currentSession.id);
    }
  }, [currentSession]);

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  const loadSessions = async () => {
    const result = await api.getChatSessions();
    if (!result.error) {
      setSessions(result.data!.sessions || []);
    }
  };

  const createSession = async () => {
    setIsCreatingSession(true);
    const result = await api.createChatSession(`Chat ${new Date().toLocaleString()}`);
    if (!result.error) {
      setSessions(prev => [result.data!, ...prev]);
      setCurrentSession(result.data!);
    }
    setIsCreatingSession(false);
  };

  const loadMessages = async (sessionId: string) => {
    const result = await api.getSessionMessages(sessionId);
    if (!result.error) {
      setMessages(result.data!.messages || []);
    }
  };

  const sendMessage = async () => {
    if (!newMessage.trim() || !currentSession) return;

    const messageContent = newMessage.trim();
    setNewMessage("");
    setIsLoading(true);

    try {
      // Send message to backend
      const result = await api.sendMessage(currentSession.id, "user", messageContent);

      if (!result.error) {
        // Generate AI response
        const aiResult = await api.generateAIReply(currentSession.id, messageContent);
        if (!aiResult.error && aiResult.data) {
          // Reload all messages to ensure proper ordering and persistence
          await loadMessages(currentSession.id);
        }
      }
    } catch (err) {
      console.error("Error sending message:", err);
    } finally {
      setIsLoading(false);
    }
  };

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  };

  return (
    <div className="grid grid-cols-12 gap-6 h-[calc(100vh-200px)]">
      {/* Sessions Sidebar */}
      <div className="col-span-3">
        <Card className="h-full">
          <CardHeader>
            <CardTitle className="text-lg">Chat Sessions</CardTitle>
            <CardDescription>Your conversation history</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <Button
              onClick={createSession}
              disabled={isCreatingSession}
              className="w-full"
            >
              {isCreatingSession ? "Creating..." : "New Chat"}
            </Button>

            <Separator />

            <div className="space-y-2 max-h-[400px] overflow-y-auto">
              {sessions.map((session) => (
                <div
                  key={session.id}
                  onClick={() => setCurrentSession(session)}
                  className={`p-3 rounded-lg cursor-pointer transition-colors ${
                    currentSession?.id === session.id
                      ? "bg-blue-50 border border-blue-200"
                      : "hover:bg-gray-50"
                  }`}
                >
                  <div className="font-medium text-sm truncate">
                    {session.title}
                  </div>
                  <div className="text-xs text-gray-500">
                    {new Date(session.updated_at).toLocaleDateString()}
                  </div>
                </div>
              ))}

              {sessions.length === 0 && (
                <div className="text-center text-gray-500 text-sm py-8">
                  No chat sessions yet. Create your first chat!
                </div>
              )}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Chat Area */}
      <div className="col-span-9">
        <Card className="h-full flex flex-col">
          <CardHeader>
            <CardTitle className="text-lg">
              {currentSession ? currentSession.title : "Select a chat session"}
            </CardTitle>
          </CardHeader>

          <CardContent className="flex-1 flex flex-col">
            {!currentSession ? (
              <div className="flex-1 flex items-center justify-center text-gray-500">
                Select a chat session from the sidebar to start messaging
              </div>
            ) : (
              <>
                {/* Messages */}
                <div className="flex-1 overflow-y-auto space-y-4 mb-4">
                  {messages.map((message) => (
                    <div
                      key={message.id}
                      className={`flex ${
                        message.role === "user" ? "justify-end" : "justify-start"
                      }`}
                    >
                      <div
                        className={`max-w-[70%] p-3 rounded-lg ${
                          message.role === "user"
                            ? "bg-blue-600 text-white"
                            : "bg-gray-100 text-gray-900"
                        }`}
                      >
                        <div className="text-sm">{message.content}</div>
                        <div className={`text-xs mt-1 ${
                          message.role === "user" ? "text-blue-100" : "text-gray-500"
                        }`}>
                          {message.created_at ? new Date(message.created_at).toLocaleTimeString() : 'Just now'}
                        </div>
                      </div>
                    </div>
                  ))}

                  {messages.length === 0 && (
                    <div className="text-center text-gray-500 py-8">
                      No messages yet. Start the conversation!
                    </div>
                  )}

                  <div ref={messagesEndRef} />
                </div>

                {/* Message Input */}
                <div className="flex space-x-2">
                  <Input
                    value={newMessage}
                    onChange={(e) => setNewMessage(e.target.value)}
                    onKeyPress={handleKeyPress}
                    placeholder="Type your message..."
                    disabled={isLoading}
                    className="flex-1"
                  />
                  <Button
                    onClick={sendMessage}
                    disabled={!newMessage.trim() || isLoading}
                  >
                    {isLoading ? "Sending..." : "Send"}
                  </Button>
                </div>
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}