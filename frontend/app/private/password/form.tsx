"use client";

import { AssetInput } from "@/assets/input";
import AssetButton from "@/assets/button";
import { KeyRound, LockKeyhole } from "lucide-react";
import { useActionState, useState } from "react";
import { ActionPassword, PasswordState } from "./handlers/password";
import { ActionLogout } from "@/lib/logout";

export default function FormPassword({ mustchange }: { mustchange: boolean }) {
  const initialState: PasswordState = {};
  const [response, responseSet] = useState("");
  const [state, formAction, pending] = useActionState(
    ActionPassword,
    initialState,
  );

  // Pesan error dari hasil terbaru (tanpa effect)
  const [seen, seenSet] = useState(state);
  if (state !== seen) {
    seenSet(state);
    if (state.error) responseSet(state.error);
  }
  const onChange = () => responseSet("");

  return (
    <div className="mx-auto flex w-96 max-w-full flex-col rounded-xl bg-slate-100 p-6 shadow-md ring ring-white">
      <div className="text-xl font-semibold">Change password</div>
      <div className="pt-1 pb-3 text-sm text-slate-600">
        {mustchange
          ? "Your account requires a new password before you can continue."
          : "Use at least 8 characters, different from your current password."}
      </div>
      <form action={formAction} className="flex flex-col gap-1">
        <AssetInput
          queryKey="password_old"
          titleInput="Current password"
          typeData="password"
          action={onChange}
        >
          <div className="text-slate-400/70">
            <KeyRound />
          </div>
        </AssetInput>
        <AssetInput
          queryKey="password_new"
          titleInput="New password"
          typeData="password"
          action={onChange}
        >
          <div className="text-slate-400/70">
            <LockKeyhole />
          </div>
        </AssetInput>
        <AssetInput
          queryKey="password_confirm"
          titleInput="Confirm new password"
          typeData="password"
          action={onChange}
        >
          <div className="text-slate-400/70">
            <LockKeyhole />
          </div>
        </AssetInput>
        <div className="min-h-6 py-1 text-sm text-red-600">{response}</div>
        <AssetButton
          className="h-10 w-full px-1.5"
          active="pasive"
          disabled={pending}
          color="dark"
        >
          {pending ? "Saving..." : "Save password"}
        </AssetButton>
      </form>
      {mustchange && (
        <button
          type="button"
          className="pt-3 text-sm text-slate-500 underline"
          onClick={() => ActionLogout()}
        >
          Logout
        </button>
      )}
    </div>
  );
}
