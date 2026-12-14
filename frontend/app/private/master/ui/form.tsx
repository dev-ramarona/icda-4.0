"use client";

import { Hash } from "lucide-react";

import AssetButton from "@/assets/button";
import AssetForm from "@/assets/form";
import { AssetInput, AssetSelect } from "@/assets/input";
import { LibFormatNumberToDate } from "@/lib/format";
import { useActionState, useEffect, useState } from "react";
import type { actionState } from "@/app/private/user/handlers/action";
import { ActionMaster } from "../handlers/action";
import {
  masterFieldType,
  masterFormType,
  masterTableType,
} from "../models/model";

// Harus sama dengan VALUE_PREFIX di handlers/action.ts
const VALUE_PREFIX = "v_";

// Karakter yang dibuang dari input. Teks boleh berisi : dan % (mis. 1:40, K3B:9%)
const STRIP_TEXT = /[^a-zA-Z0-9_|\-@.\s/:%]/g;
const STRIP_NUMBER = /[^0-9.,]/g;

function inputValue(field: masterFieldType, value: unknown) {
  if (value === null || value === undefined || value === "") return "";
  if (field.type === "date") {
    const n = Number(value);
    return n > 0 ? LibFormatNumberToDate(n) : "";
  }
  return String(value);
}

export default function FormMaster({
  table,
  actionData,
  actionSet,
}: {
  table: masterTableType;
  actionData?: masterFormType;
  actionSet: React.Dispatch<React.SetStateAction<masterFormType | undefined>>;
}) {
  const [state, actionForm, pending] = useActionState(ActionMaster, {});
  // Pesan = hasil action terakhir, kecuali sudah ditutup (form diubah / dibatalkan)
  const [cleared, clearedSet] = useState<actionState>();
  const response = cleared === state ? undefined : state;
  const responseSet = () => clearedSet(state);
  const actionClose = () => {
    actionSet(undefined);
    clearedSet(state);
  };
  // Tutup otomatis 1 detik setelah berhasil
  useEffect(() => {
    if (!state.success) return;
    const timer = setTimeout(() => {
      actionSet(undefined);
      clearedSet(state);
    }, 1000);
    return () => clearTimeout(timer);
  }, [state, actionSet]);

  const create = actionData?.create ?? false;
  const row = actionData?.row ?? {};
  // Create: semua field key/edit/virtual. Update: key (read only kecuali
  // tabel mengizinkan ubah key) + field edit.
  const fields = table.fields.filter((f) =>
    create
      ? f.is_key || f.edit || f.virtual
      : !f.virtual && (f.is_key || f.edit),
  );
  const hasHistory = table.fields.some((f) => f.key === "hstory");
  const label = `${create ? "Create" : "Update"} ${table.title}`;

  return (
    <AssetForm
      className="max-h-[90dvh] grid-cols-1 overflow-y-auto md:grid-cols-2"
      actionData={actionData}
      actionSet={actionSet}
      responseSet={responseSet}
      actionForm={actionForm}
    >
      <div className="col-span-1 text-xl font-semibold md:col-span-2">
        {label}
      </div>
      <input type="hidden" name="sub" value={table.sub} />
      <input type="hidden" name="action" value={create ? "create" : "update"} />
      <input type="hidden" name="id" value={String(row.id ?? "")} />

      {/* key = nonce supaya isian form lama tidak terbawa saat dibuka lagi */}
      <div
        key={actionData?.nonce ?? 0}
        className="col-span-1 grid grid-cols-1 gap-3 md:col-span-2 md:grid-cols-2"
      >
        {fields.map((f) => {
          const readOnly = !create && f.is_key && !table.key_edit;
          const value = inputValue(f, row[f.key]);
          const title = f.hint ? `${f.label} (${f.hint})` : f.label;
          return (
            <div key={f.key}>
              <div className="pb-1 text-xs font-semibold text-slate-600">
                {f.label}
                {f.required && !readOnly && (
                  <span className="text-red-600"> *</span>
                )}
              </div>
              {f.options && f.options.length > 0 && !readOnly ? (
                <AssetSelect
                  className="h-7 w-full"
                  queryKey={VALUE_PREFIX + f.key}
                  titleInput={title}
                  selectVal={f.options}
                  queryVal={value}
                />
              ) : (
                <AssetInput
                  className="h-7 w-full"
                  queryKey={VALUE_PREFIX + f.key}
                  titleInput={title}
                  typeData={f.type === "date" ? "date" : "text"}
                  queryVal={value}
                  readOnly={readOnly}
                  stripChars={f.type === "string" ? STRIP_TEXT : STRIP_NUMBER}
                  actionInput={f.upper ? (s) => s.toUpperCase() : undefined}
                >
                  {f.type !== "string" && f.type !== "date" ? (
                    <Hash />
                  ) : undefined}
                </AssetInput>
              )}
            </div>
          );
        })}
      </div>

      {table.sync_note && (
        <div className="col-span-1 rounded-lg bg-sky-50 px-2.5 py-2 text-xs text-sky-900 ring-1 ring-sky-200 md:col-span-2">
          {table.sync_note}
        </div>
      )}
      {!create && hasHistory && (
        <div className="col-span-1 text-xs text-slate-500 md:col-span-2">
          The previous value is kept in the history column, the same way the old
          ICDA did.
        </div>
      )}
      <div className="col-span-1 w-full py-1 text-center text-red-600 md:col-span-2">
        {response?.error}
      </div>
      <div className="col-span-1 w-full py-1 text-center font-semibold text-green-600 md:col-span-2">
        {response?.success}
      </div>
      <div className="col-span-1 md:col-span-2">
        <div className="flex h-10 w-full items-center justify-center gap-3">
          <AssetButton
            className="h-full w-40 max-w-1/3"
            active="pasive"
            color="dark"
            type="submit"
          >
            <div>{pending ? "Wait" : label.split(" ")[0]}</div>
          </AssetButton>
          <AssetButton
            className="h-full w-40 max-w-1/3"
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
