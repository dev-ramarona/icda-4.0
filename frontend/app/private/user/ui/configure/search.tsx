"use client";

import AssetButton from "@/assets/button";
import { AssetDownload } from "@/assets/download";
import { AssetInput } from "@/assets/input";
import { Filter, FilterX, SearchCodeIcon, UserPlus2Icon } from "lucide-react";
import { AssetLayoutScrolly } from "@/assets/layout";
import {
  accountsType,
  formatsType,
  permitsType,
  rolesType,
} from "../../models/model";
import { HandleQueryReplace } from "@/lib/query";
import { useEffect, useState } from "react";
import { AssetLoading } from "@/assets/loading";

export default function SearchConfigure({
  config,
  accountSet,
  roleSet,
  formatSet,
  permitSet,
  searchVal,
  canCreate,
  canDownload,
}: {
  config: string;
  accountSet?: React.Dispatch<React.SetStateAction<accountsType | undefined>>;
  roleSet?: React.Dispatch<React.SetStateAction<rolesType | undefined>>;
  formatSet?: React.Dispatch<React.SetStateAction<formatsType | undefined>>;
  permitSet?: React.Dispatch<React.SetStateAction<permitsType | undefined>>;
  searchVal?: string;
  canCreate?: boolean;
  canDownload?: boolean;
}) {
  const action = () => {
    switch (config) {
      case "roles":
        roleSet &&
          roleSet({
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
          });
        break;
      case "formats":
        formatSet &&
          formatSet({
            key: "",
            title: "",
            menu: "",
            sub: "",
            module: "",
            fields: [],
            status: "",
            created: 0,
            updated: 0,
            createn: true,
          });
        break;

      case "permits":
        permitSet &&
          permitSet({
            key: "",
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
          });
        break;
      default:
        accountSet &&
          accountSet({
            username: "",
            password: "",
            email: "",
            namefull: "",
            role: "",
            status: "",
            created: 0,
            updated: 0,
            createn: true,
          });
    }
  };

  const [queryReplace, wait] = HandleQueryReplace();
  // Mulai dari nilai search di URL, supaya klik filter tanpa mengetik
  // tidak menghapus pencarian yang sedang aktif
  const [tempval, tempvalSet] = useState(searchVal ?? "");
  useEffect(() => tempvalSet(searchVal ?? ""), [searchVal]);
  const funcSearch = (search: string) =>
    queryReplace({ search: search, page: "" });
  const functReset = () => {
    tempvalSet("");
    queryReplace({ search: "", page: "" });
  };
  const placeholder: Record<string, string> = {
    accounts: "Search by username, name, email, role or status...",
    roles: "Search by role key, title, description or status...",
    formats: "Search by format key, title, menu, sub or status...",
    permits: "Search by permit key, title, menu, sub, endpoint or status...",
  };
  return (
    <AssetLayoutScrolly className="h-fit p-1">
      <AssetLoading show={wait} size="sm" />
      <div className="grid grid-cols-1 items-center gap-3 lg:grid-cols-5">
        <div className="col-span-1 p-1 md:col-span-4">
          <div className="flex gap-1">
            <AssetInput
              className="h-8 w-full"
              queryKey="user_search"
              titleInput={placeholder[config] ?? "Search..."}
              titleHide={true}
              typeData="text"
              queryVal={searchVal}
              action={(e) => tempvalSet(e.currentTarget.value)}
              actionEnter={(e) => funcSearch(e.currentTarget.value)}
            >
              <SearchCodeIcon className="text-slate-400" />
            </AssetInput>
            <AssetButton
              className="h-8 w-10"
              color="dark"
              active="pasive"
              type="submit"
              action={() => funcSearch(tempval)}
            >
              <Filter className="h-4 text-slate-100" />
            </AssetButton>
            <AssetButton
              className="h-8 w-10"
              color="danger"
              active="pasive"
              type="button"
              action={() => functReset()}
            >
              <FilterX className="h-4 text-white" strokeWidth="3" />
            </AssetButton>
          </div>
        </div>
        <div className="flex w-full items-center gap-3 p-1">
          {canCreate && (
            <AssetButton
              className="h-8 w-full"
              color="dark"
              active="pasive"
              action={action}
            >
              <UserPlus2Icon className="h-4 text-white" strokeWidth="3" />
              Create {config}
            </AssetButton>
          )}
          {canDownload && (
            <AssetDownload
              className={canCreate ? "h-8 w-24 shrink-0" : "h-8 w-full"}
              target={`user-${config.replace(/s$/, "")}`}
              params={{ search: searchVal }}
            />
          )}
        </div>
      </div>
    </AssetLayoutScrolly>
  );
}
