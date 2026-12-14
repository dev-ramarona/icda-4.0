"use client";

import AssetForm from "@/assets/form";
import { accountsType } from "../../models/model";
import { actionState, ActionAccount } from "../../handlers/action";
import { AssetInput, AssetSelect } from "@/assets/input";
import { STRIP_FREE_TEXT } from "@/lib/format";
import {
  ActivitySquare,
  AtSign,
  LockKeyholeIcon,
  Mail,
  ShieldUser,
  User2,
} from "lucide-react";
import { useActionState, useEffect, useRef, useState } from "react";
import AssetButton from "@/assets/button";

export default function FormAccounts({
  actionSet,
  actionData,
  keyRoles,
}: {
  actionSet: React.Dispatch<React.SetStateAction<accountsType | undefined>>;
  actionData?: accountsType;
  keyRoles: string[];
}) {
  // Action
  const ActionInit: actionState = {};
  const [actionState, actionForm, actionPending] = useActionState(
    ActionAccount,
    ActionInit,
  );
  const actionClose = () => {
    actionSet(undefined);
    responseSet(undefined);
  };

  // Response action
  const timeRef = useRef<NodeJS.Timeout | null>(null);
  const [response, responseSet] = useState<actionState>();
  useEffect(() => {
    if (actionState.error) responseSet({ error: actionState.error });
    if (actionState.success) {
      responseSet({ success: actionState.success });
      if (timeRef.current) clearTimeout(timeRef.current);
      timeRef.current = setTimeout(async () => {
        responseSet(undefined);
        actionClose();
      }, 1000);
    }
  }, [actionState]);

  // Label dari data; status di-reset tiap form dibuka (data berubah), supaya
  // status dari data sebelumnya tidak terbawa saat membuat akun baru
  const label = actionData?.createn ? "Create Account" : "Update Account";
  const [status, statusSet] = useState<string>("passive");
  const [opened, openedSet] = useState(actionData);
  if (actionData !== opened) {
    openedSet(actionData);
    statusSet(actionData?.status || "passive");
  }

  return (
    <AssetForm
      className="grid-cols-1 md:grid-cols-2"
      actionData={actionData}
      actionSet={actionSet}
      responseSet={responseSet}
      actionForm={actionForm}
    >
      <div className="col-span-1 text-xl font-semibold md:col-span-2">
        {label}
      </div>
      <AssetInput
        className="hidden"
        typeData="hidden"
        queryKey="action"
        queryVal={actionData?.createn ? "create" : "update"}
      />
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Username
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="username"
          titleInput="e.g johndoe"
          typeData="text"
          queryVal={actionData?.username}
          readOnly={!actionData?.createn}
        >
          <AtSign className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Password
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="password"
          titleInput={
            actionData?.createn
              ? "Temporary password, user changes it at first login"
              : "Empty = keep; filled = user must change it at login"
          }
          typeData="password"
          queryVal={actionData?.password}
        >
          <LockKeyholeIcon className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Staff Name
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="namefull"
          stripChars={STRIP_FREE_TEXT}
          titleInput="e.g John Doe"
          typeData="text"
          queryVal={actionData?.namefull}
        >
          <User2 className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Staff Email
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="email"
          titleInput="e.g john.doe@company.com"
          typeData="email"
          queryVal={actionData?.email}
        >
          <Mail className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div className="col-span-1 md:col-span-2">
        <div className="pb-1 text-xs font-semibold text-slate-600">Roles</div>
        <AssetSelect
          className="h-7 w-full"
          queryKey="role"
          titleInput="Select role"
          selectVal={keyRoles}
          queryVal={actionData?.role}
        >
          <ShieldUser className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div className="col-span-1 md:col-span-2">
        <div className="pb-1 text-xs font-semibold text-slate-600">Status</div>
        <AssetSelect
          className="h-7 w-full"
          queryKey="status"
          titleInput="Select status"
          selectVal={["active", "passive", "inactive"]}
          queryVal={status}
        >
          <ActivitySquare className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div className="col-span-1 w-full py-1 text-center text-red-600 duration-300 md:col-span-2">
        {response?.error}
      </div>
      <div className="col-span-1 w-full py-1 text-center font-semibold text-green-600 duration-300 md:col-span-2">
        {response?.success}
      </div>
      <div className="col-span-1 md:col-span-2">
        <div className="flex h-10 w-full items-center justify-center gap-3">
          <AssetButton
            className="lorem h-full w-40 max-w-1/3"
            active="pasive"
            color="dark"
            type="submit"
          >
            <div>{actionPending ? "Wait" : label}</div>
          </AssetButton>
          <AssetButton
            className="lorem h-full w-40 max-w-1/3"
            active="pasive"
            color="danger"
            type="button"
            action={actionClose}
          >
            <div>Cancel</div>
          </AssetButton>
        </div>
      </div>
    </AssetForm>
  );
}
