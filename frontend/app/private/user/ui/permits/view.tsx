"use client";

import { permitsType, queryUserType, menusType } from "../../models/model";
import ManageShell from "../manage/shell";
import FormPermits from "./form";

// Halaman /private/user/permits: tabel + form (modal) memakai kerangka bersama
export default function PermitsView({
  rows,
  total,
  error,
  querys,
  canCreate,
  canUpdate,
  canDownload,
  menus,
}: {
  rows: permitsType[];
  total: number;
  error?: string;
  querys: queryUserType;
  canCreate: boolean;
  canUpdate: boolean;
  canDownload: boolean;
  menus: menusType[];
}) {
  return (
    <ManageShell<permitsType>
      tab="permits"
      rows={rows}
      total={total}
      error={error}
      querys={querys}
      firstKey="key"
      blank={{
        key: "",
        description: "",
        title: "",
        menu: "",
        sub: "",
        module: "",
        action: "",
        endpoint: "",
        method: "",
        status: "",
        created: 0,
        updated: 0,
        createn: true,
      }}
      canCreate={canCreate}
      canUpdate={canUpdate}
      canDownload={canDownload}
      renderForm={(data, set) => (
        <FormPermits actionData={data} actionSet={set} menus={menus} />
      )}
    />
  );
}
