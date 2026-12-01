"use client";

import AssetButton from "@/assets/button";
import { AssetDownload } from "@/assets/download";
import { AssetInput } from "@/assets/input";
import { AssetLayoutScrolly } from "@/assets/layout";
import { AssetLoading } from "@/assets/loading";
import { HandleQueryReplace } from "@/lib/query";
import {
  CalendarArrowDown,
  CalendarArrowUp,
  FilePlus2,
  SearchCode,
  SearchX,
  TextSearch,
} from "lucide-react";
import { FormEvent } from "react";
import { masterTableType, queryMasterType } from "../models/model";

export default function SearchMaster({
  table,
  querys,
  onCreate,
}: {
  table: masterTableType;
  querys: queryMasterType;
  onCreate?: () => void; // kosong = tidak punya izin create
}) {
  const [queryReplace, wait] = HandleQueryReplace();
  const searchable = (table.search ?? [])
    .map((key) => table.fields.find((f) => f.key === key)?.label ?? key)
    .map((label) => label.toLowerCase())
    .join(", ");

  const funcSearch = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const get = (key: string) => String(form.get(key) ?? "").trim() || null;
    queryReplace({
      page: null,
      search: get("search"),
      date_start: table.date_field ? get("date_start") : null,
      date_end: table.date_field ? get("date_end") : null,
    });
  };
  const funcReset = () =>
    queryReplace({ page: null, search: null, date_start: null, date_end: null });

  return (
    <AssetLayoutScrolly className="h-fit p-1">
      <AssetLoading show={wait} size="sm" />
      <form
        onSubmit={funcSearch}
        className="flex flex-wrap items-center justify-center gap-x-3 gap-y-6 px-1 pt-6 pb-1"
      >
        {table.date_field && (
          <div className="flex items-center gap-1">
            <AssetInput
              className="h-8 w-36 md:w-40"
              queryKey="date_start"
              titleInput="Date start"
              typeData="date"
              queryVal={querys.date_start}
            >
              <CalendarArrowDown className="text-slate-400" />
            </AssetInput>
            <div className="mx-1 h-6 w-1 rotate-12 rounded-full bg-slate-400" />
            <AssetInput
              className="h-8 w-36 md:w-40"
              queryKey="date_end"
              titleInput="Date end"
              typeData="date"
              queryVal={querys.date_end}
            >
              <CalendarArrowUp className="text-slate-400" />
            </AssetInput>
          </div>
        )}
        <AssetInput
          className="h-8 w-64 md:w-72"
          queryKey="search"
          titleInput={`Search ${searchable}`}
          typeData="text"
          queryVal={querys.search}
          actionInput={(s) => s.toUpperCase()}
        >
          <TextSearch className="text-slate-400" />
        </AssetInput>
        <div className="flex w-full items-center justify-center gap-1 md:w-fit">
          <AssetButton
            className="h-8 w-10"
            color="dark"
            active="pasive"
            type="submit"
          >
            <SearchCode className="h-5 text-slate-100" strokeWidth="2.5" />
          </AssetButton>
          <AssetButton
            className="h-8 w-10"
            color="danger"
            active="pasive"
            type="button"
            action={funcReset}
          >
            <SearchX className="h-5 text-white" strokeWidth="2.5" />
          </AssetButton>
          {onCreate && (
            <AssetButton
              className="h-8 w-24"
              color="dark"
              active="pasive"
              type="button"
              action={onCreate}
            >
              <div className="flex items-center gap-1 font-semibold text-white">
                <FilePlus2 className="h-4" strokeWidth="2.5" />
                Create
              </div>
            </AssetButton>
          )}
          {table.can_download && (
            <AssetDownload
              target={`master-${table.sub}`}
              params={{
                search: querys.search,
                date_start: table.date_field ? querys.date_start : null,
                date_end: table.date_field ? querys.date_end : null,
              }}
            />
          )}
        </div>
      </form>
    </AssetLayoutScrolly>
  );
}
