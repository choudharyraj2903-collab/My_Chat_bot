"use client";

import { useEffect, useState } from "react";
import { useSearchParams, useRouter } from "next/navigation";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { api } from "@/lib/api";

export default function ConfirmPage() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const [status, setStatus] = useState<"loading" | "success" | "error">("loading");
  const [message, setMessage] = useState("");

  useEffect(() => {
    const token = searchParams.get("token");

    if (!token) {
      setStatus("error");
      setMessage("No confirmation token found in URL");
      return;
    }

    // Call the backend confirm endpoint
    const confirmToken = async () => {
      const result = await api.confirm(token);

      if (result.error) {
        setStatus("error");
        setMessage(result.error);
      } else {
        setStatus("success");
        setMessage("Email confirmed successfully! You are now logged in.");
        // Redirect to chat after a short delay
        setTimeout(() => {
          router.push("/chat");
        }, 2000);
      }
    };

    confirmToken();
  }, [searchParams, router]);

  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-100">
      <Card className="w-[400px] max-w-sm">
        <CardHeader>
          <CardTitle>Email Confirmation</CardTitle>
          <CardDescription>
            {status === "loading" && "Confirming your email address..."}
            {status === "success" && "Confirmation successful!"}
            {status === "error" && "Confirmation failed"}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {status === "loading" && (
              <div className="flex items-center justify-center">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
              </div>
            )}

            {message && (
              <div className={`p-3 rounded-md text-sm ${
                status === "success"
                  ? "bg-green-50 text-green-800 border border-green-200"
                  : "bg-red-50 text-red-800 border border-red-200"
              }`}>
                {message}
              </div>
            )}

            {status === "error" && (
              <Button
                onClick={() => router.push("/")}
                className="w-full"
              >
                Back to Login
              </Button>
            )}

            {status === "success" && (
              <div className="text-center text-sm text-gray-600">
                Redirecting to chat...
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}