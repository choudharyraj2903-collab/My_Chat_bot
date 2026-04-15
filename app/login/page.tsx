"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { api } from "@/lib/api";

export default function LoginCard() {
  const router = useRouter();

  const [email, setEmail] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"success" | "error" | "">("");

  const validateEmail = (email: string) => {
    const iitkRegex = /^[a-zA-Z0-9._%+-]+@iitk\.ac\.in$/;
    return iitkRegex.test(email);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateEmail(email)) {
      setMessage("Please enter a valid IITK email address (@iitk.ac.in)");
      setMessageType("error");
      return;
    }

    setIsLoading(true);
    setMessage("");

    const result = await api.login(email);

    if (result.error) {
      setMessage(result.error);
      setMessageType("error");
    } else {
      // ✅ redirect on success
      router.push("/chat");
    }

    setIsLoading(false);
  };

  return (
    <Card className="w-[400px] max-w-sm">
      <CardHeader>
        <CardTitle>Login for ChatBot</CardTitle>
        <CardDescription>
          Enter your IITK email to login
        </CardDescription>
      </CardHeader>

      <CardContent>
        <form onSubmit={handleSubmit}>
          <FieldGroup className="space-y-4">
            <Field>
              <FieldLabel htmlFor="email">Email</FieldLabel>
              <Input
                id="email"
                type="email"
                placeholder="your_roll@iitk.ac.in"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                disabled={isLoading}
                required
              />
              <FieldDescription>
                Only @iitk.ac.in email addresses are allowed
              </FieldDescription>
            </Field>

            {message && (
              <div
                className={`p-3 rounded-md text-sm ${
                  messageType === "success"
                    ? "bg-green-50 text-green-800 border border-green-200"
                    : "bg-red-50 text-red-800 border border-red-200"
                }`}
              >
                {message}
              </div>
            )}

            <Field orientation="horizontal">
              <Button
                type="reset"
                variant="outline"
                onClick={() => {
                  setEmail("");
                  setMessage("");
                }}
                disabled={isLoading}
              >
                Reset
              </Button>

              <Button type="submit" disabled={isLoading}>
                {isLoading ? "Logging in..." : "Login"}
              </Button>
            </Field>

            <Button
              type="button"
              variant="secondary"
              className="w-full"
              onClick={() => router.push("/")}
            >
              Go to Sign up Page
            </Button>
          </FieldGroup>
        </form>
      </CardContent>
    </Card>
  );
}