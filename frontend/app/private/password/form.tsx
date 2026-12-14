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
      <form action={formAction} className="flex flex-col gap-3">
        <AssetInput
          queryKey="password_old"
          label="Current password"
            titleInput="Current password"
          typeData="password"
          action={onChange}
        >
          <KeyRound />
        </AssetInput>
        <AssetInput
          queryKey="password_new"
          label="New password"
            titleInput="At least 8 characters"
          typeData="password"
          action={onChange}
        >
          <LockKeyhole />
        </AssetInput>
        <AssetInput
          queryKey="password_confirm"
          label="Confirm new password"
            titleInput="Type the new password again"
          typeData="password"
          action={onChange}
        >
          <LockKeyhole />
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
