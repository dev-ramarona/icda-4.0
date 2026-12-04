"use client";

import { rolesType, queryUserType } from "../../models/model";
import ManageShell from "../manage/shell";
import FormRoles from "./form";

// Halaman /private/user/roles: tabel + form (modal) memakai kerangka bersama
export default function RolesView({
  rows,
  total,
  error,
  querys,
  canCreate,
  canUpdate,
  canDownload,
  keyFormats,
  keyPermits,
}: {
  rows: rolesType[];
  total: number;
  error?: string;
  querys: queryUserType;
  canCreate: boolean;
  canUpdate: boolean;
  canDownload: boolean;
  keyFormats: string[];
  keyPermits: string[];
}) {
  return (
    <ManageShell<rolesType>
      tab="roles"
      rows={rows}
      total={total}
      error={error}
      querys={querys}
      firstKey="key"
      blank={{
        key: "",
        title: "",
        description: "",
        filters: [],
        formats: [],
        permits: [],
        status: "",
        created: 0,
        updated: 0,
        createn: true,
      }}
      canCreate={canCreate}
      canUpdate={canUpdate}
      canDownload={canDownload}
      renderForm={(data, set) => (
        <FormRoles
          actionData={data}
          actionSet={set}
          formatKeys={keyFormats}
          permitKeys={keyPermits}
        />
      )}
    />
  );
}
