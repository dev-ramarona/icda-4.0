"use client";

import { formatsType, queryUserType, menusType } from "../../models/model";
import ManageShell from "../manage/shell";
import FormFormats from "./form";

// Halaman /private/user/formats: tabel + form (modal) memakai kerangka bersama
export default function FormatsView({
  rows,
  total,
  error,
  querys,
  canCreate,
  canUpdate,
  canDownload,
  menus,
}: {
  rows: formatsType[];
  total: number;
  error?: string;
  querys: queryUserType;
  canCreate: boolean;
  canUpdate: boolean;
  canDownload: boolean;
  menus: menusType[];
}) {
  return (
    <ManageShell<formatsType>
      tab="formats"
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
        fields: [],
        status: "",
        created: 0,
        updated: 0,
        createn: true,
      }}
      canCreate={canCreate}
      canUpdate={canUpdate}
      canDownload={canDownload}
      renderForm={(data, set) => (
        <FormFormats actionData={data} actionSet={set} menus={menus} />
      )}
    />
  );
}
