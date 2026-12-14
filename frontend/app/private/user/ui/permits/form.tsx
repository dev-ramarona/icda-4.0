import { AssetInput, AssetSelect } from "@/assets/input";
import {
  STRIP_ACCESS_KEY,
  STRIP_ACCESS_SEGMENT,
  STRIP_ENDPOINT,
  toAccessKey,
  toEndpoint,
  STRIP_FREE_TEXT,
} from "@/lib/format";
import {
  ActivitySquare,
  GitBranchPlus,
  KeyRound,
  Boxes,
  Heading,
  ListTree,
  Zap,
  Route,
  FileText,
} from "lucide-react";
import { menusType, permitsType } from "../../models/model";
import { menuSubOptions } from "../../utils/search";
import AssetButton from "@/assets/button";
import { useActionState, useEffect, useRef, useState } from "react";
import AssetForm from "@/assets/form";
import { ActionPermit, actionState } from "../../handlers/action";

export default function FormPermits({
  actionSet,
  actionData,
  menus,
}: {
  actionSet: React.Dispatch<React.SetStateAction<permitsType | undefined>>;
  actionData?: permitsType;
  menus: menusType[];
}) {
  // Action
  const ActionInit: actionState = {};
  const [actionState, actionForm, actionPending] = useActionState(
    ActionPermit,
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

  const create = !!actionData?.createn;

  // Label dari data; status di-reset tiap form dibuka (data berubah)
  const label = actionData?.createn ? "Create Permit" : "Update Permit";
  const [status, statusSet] = useState<string>("active");
  const [opened, openedSet] = useState(actionData);
  if (actionData !== opened) {
    openedSet(actionData);
    statusSet(actionData?.status || "active");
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
      {/* Saat update, segmen permit tidak bisa diubah karena membentuk key */}
      {!create && (
        <div className="col-span-1 md:col-span-2">
          <div className="pb-1 text-xs font-semibold text-slate-600">
            Permit key
          </div>
          <AssetInput
            className="h-7 w-full"
            queryKey="key"
            stripChars={STRIP_ACCESS_KEY}
            actionInput={toAccessKey}
            typeData="text"
            queryVal={actionData?.key}
            readOnly={true}
          >
            <KeyRound className="w-4 text-slate-400" />
          </AssetInput>
        </div>
      )}
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Menu / Sub
        </div>
        <AssetSelect
          className="h-7 w-full"
          queryKey="menusub"
          titleInput="Select menu / sub"
          selectVal={menuSubOptions(menus)}
          queryVal={
            actionData?.menu ? `${actionData.menu}/${actionData.sub}` : ""
          }
          readOnly={!create}
        >
          <ListTree className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">Method</div>
        <AssetSelect
          className="h-7 w-full"
          queryKey="method"
          titleInput="Select method"
          selectVal={["GET", "POST", "PATCH", "PUT", "DELETE"]}
          queryVal={actionData?.method || "GET"}
          readOnly={!create}
        >
          <GitBranchPlus className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">Module</div>
        <AssetInput
          className="h-7 w-full"
          queryKey="module"
          stripChars={STRIP_ACCESS_SEGMENT}
          actionInput={toAccessKey}
          titleInput="e.g DETAIL / INSIGHT / AGGREGATES / DATA"
          typeData="text"
          queryVal={actionData?.module}
          readOnly={!create}
        >
          <Boxes className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">Action</div>
        <AssetInput
          className="h-7 w-full"
          queryKey="permit_action"
          stripChars={STRIP_ACCESS_SEGMENT}
          actionInput={toAccessKey}
          titleInput="e.g VIEW / DOWNLOAD / CREATE / UPDATE"
          typeData="text"
          queryVal={actionData?.action}
          readOnly={!create}
        >
          <Zap className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">Title</div>
        <AssetInput
          className="h-7 w-full"
          queryKey="title"
          stripChars={STRIP_FREE_TEXT}
          titleInput="e.g View Revenue Insight"
          typeData="text"
          queryVal={actionData?.title}
        >
          <Heading className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Description
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="description"
          stripChars={STRIP_FREE_TEXT}
          titleInput="What this permit allows"
          typeData="text"
          queryVal={actionData?.description}
        >
          <FileText className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Endpoint
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="endpoint"
          stripChars={STRIP_ENDPOINT}
          actionInput={toEndpoint}
          titleInput="Backend route, e.g /icda/v1/flight/revenue-insight"
          typeData="text"
          queryVal={actionData?.endpoint}
        >
          <Route className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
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
