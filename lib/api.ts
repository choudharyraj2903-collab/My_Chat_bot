const API_BASE = "http://localhost:8080";

export interface ApiResponse<T = any> {
  data?: T;
  error?: string;
}

export interface User {
  id: string;
  email: string;
  is_verified: boolean;
}

export interface ChatSession {
  id: string;
  title: string;
  user_id: string;
  created_at: string;
  updated_at: string;
}

export interface Message {
  id: string;
  session_id: string;
  role: "user" | "assistant";
  content: string;
  metadata?: any;
  created_at: string;
}

class ApiClient {
  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    try {
      const response = await fetch(`${API_BASE}${endpoint}`, {
        ...options,
        credentials: "include",
        headers: {
          "Content-Type": "application/json",
          ...options.headers,
        },
      });

      let data: any = null;

      const contentType = response.headers.get("content-type");

      if (contentType && contentType.includes("application/json")) {
        data = await response.json();
      } else {
        const text = await response.text();
        data = { error: text };
      }

      if (!response.ok) {
        return {
          error: data?.error || data?.message || `HTTP ${response.status}`,
        };
      }

      return { data };
    } catch (error) {
      console.error("API request failed:", error);
      return { error: "Network or parsing error" };
    }
  }

  // 🔥 NEW: LOGIN METHOD (this is what you were missing)
  async login(email: string) {
    return this.request<{ message: string }>("/login", {
      method: "POST",
      body: JSON.stringify({ email }),
    });
  }

  // Existing Authentication endpoints
  async authenticate(email: string) {
    return this.request("/authenticate", {
      method: "POST",
      body: JSON.stringify({ email }),
    });
  }

  async confirm(token: string) {
    return this.request(`/confirm?token=${encodeURIComponent(token)}`);
  }

  async getProfile() {
    return this.request<User>("/profile");
  }

  // Chat endpoints
  async getChatSessions() {
    return this.request<{ sessions: ChatSession[] }>("/chat/sessions");
  }

  async createChatSession(title: string) {
    return this.request<ChatSession>("/chat/sessions", {
      method: "POST",
      body: JSON.stringify({ title }),
    });
  }

  async getSessionMessages(sessionId: string) {
    return this.request<{ messages: Message[] }>(
      `/chat/messages?session_id=${sessionId}`
    );
  }

  async sendMessage(
    sessionId: string,
    role: "user" | "assistant",
    content: string,
    metadata?: any
  ) {
    return this.request<Message>(
      `/chat/messages?session_id=${sessionId}`,
      {
        method: "POST",
        body: JSON.stringify({
          role,
          content,
          metadata,
        }),
      }
    );
  }

  async generateAIReply(sessionId: string, userMessage: string) {
    return this.request<Message>("/chat/ai-reply", {
      method: "POST",
      body: JSON.stringify({
        session_id: sessionId,
        user_message: userMessage,
      }),
    });
  }
}

export const api = new ApiClient();