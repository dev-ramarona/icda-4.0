"use client";

import { accountsType, queryUserType } from "../../models/model";
import ManageShell from "../manage/shell";
import FormAccounts from "./form";

// Halaman /private/user/accounts: tabel + form (modal) memakai kerangka bersama
export default function AccountsView({
  rows,
  total,
  error,
  querys,
  canCreate,
  canUpdate,
  canDownload,
  keyRoles,
}: {
  rows: accountsType[];
  total: number;
  error?: string;
  querys: queryUserType;
  canCreate: boolean;
  canUpdate: boolean;
  canDownload: boolean;
  keyRoles: string[];
}) {
  return (
    <ManageShell<accountsType>
      tab="accounts"
      rows={rows}
      total={total}
      error={error}
      querys={querys}
      firstKey="username"
      blank={{
        username: "",
        password: "",
        email: "",
        namefull: "",
        role: "",
        status: "",
        created: 0,
        updated: 0,
        createn: true,
      }}
      canCreate={canCreate}
      canUpdate={canUpdate}
      canDownload={canDownload}
      toEdit={(r) => ({ ...r, password: "" })}
      renderForm={(data, set) => (
        <FormAccounts actionData={data} actionSet={set} keyRoles={keyRoles} />
      )}
    />
  );
}
