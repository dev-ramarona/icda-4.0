"use client";
import { AssetInput, AssetSelect } from "@/assets/input";
import {
  ActivitySquare,
  FileSlidersIcon,
  Heading,
  Text,
  GitCompare,
  KeyRound,
  LayoutPanelTop,
  PlusCircleIcon,
  ShieldKeyholeIcon,
  Variable,
  XCircle,
} from "lucide-react";

import AssetButton from "@/assets/button";
import { useActionState, useEffect, useRef, useState } from "react";
import { filtersType, rolesType } from "../../models/model";
import { AnimatePresence, motion } from "motion/react";
import AssetForm from "@/assets/form";
import { ActionRole, actionState } from "../../handlers/action";

export default function FormRoles({
  actionSet,
  actionData,
  formatKeys,
  permitKeys,
}: {
  actionSet: React.Dispatch<React.SetStateAction<rolesType | undefined>>;
  actionData?: rolesType;
  formatKeys: string[];
  permitKeys: string[];
}) {
  // Action
  const ActionInit: actionState = {};
  const [actionState, actionForm, actionPending] = useActionState(
    ActionRole,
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

  // Label dari data; status & filter di-reset tiap form dibuka (data berubah)
  const label = actionData?.createn ? "Create Role" : "Update Role";
  const [status, statusSet] = useState<string>("active");
  const filterBlank: filtersType = { field: "", operator: "in", value: [] };
  const [filter, filterSet] = useState<filtersType[]>([filterBlank]);
  const [opened, openedSet] = useState(actionData);
  if (actionData !== opened) {
    openedSet(actionData);
    statusSet(actionData?.status || "active");
    filterSet(
      actionData && actionData.filters.length > 0
        ? actionData.filters
        : [filterBlank],
    );
  }
  const addFilter = () => {
    if (filter.length > 5) {
      responseSet({ error: "maximum filter" });
    } else filterSet((prev) => [...prev, filterBlank]);
  };
  const removeFilter = (idx: number) => {
    if (filter.length > 1)
      filterSet(filter.filter((_, index) => index !== idx));
  };
  return (
    <AssetForm
      className="grid-cols-1"
      actionData={actionData}
      actionSet={actionSet}
      responseSet={responseSet}
      actionForm={actionForm}
    >
      <div className="text-xl font-semibold">{label}</div>
      <AssetInput
        className="hidden"
        typeData="hidden"
        queryKey="action"
        queryVal={actionData?.createn ? "create" : "update"}
      />
      <div>
        <div className="p-1 text-sm font-medium">Role key</div>
        <AssetInput
          className="h-7 w-full"
          titleHide={true}
          queryKey="key"
          titleInput="RLE:(MODUL):(REGION):(AKSES):(EDIT) e.g RLE:REVENUE:JAWA:VIEW:NONE"
          typeData="text"
          queryVal={actionData?.key}
          readOnly={!actionData?.createn}
        >
          <ShieldKeyholeIcon className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="p-1 text-sm font-medium">Title</div>
        <AssetInput
          className="h-7 w-full"
          titleHide={true}
          queryKey="title"
          titleInput="e.g Revenue Jawa"
          typeData="text"
          queryVal={actionData?.title}
        >
          <Heading className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="p-1 text-sm font-medium">Description</div>
        <AssetInput
          className="h-7 w-full"
          titleHide={true}
          queryKey="description"
          titleInput="What this role can do"
          typeData="text"
          queryVal={actionData?.description}
        >
          <Text className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div>
        <div className="p-1 text-sm font-medium">Data filter</div>
        <div className="px-1 pb-1 text-xs text-slate-500">
          Leave the field empty to allow all data. Separate values with |
        </div>
        <AnimatePresence>
          {filter.map((val, idx) => (
            <motion.div
              initial={{ opacity: 0, x: 20 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: -20 }}
              transition={{ duration: 0.2 }}
              key={idx}
            >
              <div className="flex gap-3">
                <div className="w-full">
                  <div className="p-1 text-xs font-medium">Field</div>
                  {/* Filter baris khusus (infant, wchr, ...) ada di format */}
                  <AssetSelect
                    className="h-7 w-full"
                    titleHide={true}
                    queryKey="field"
                    titleInput="No filter"
                    selectVal={[
                      "region",
                      "airline_operating",
                      "departure",
                      "route_operating",
                    ]}
                    queryVal={val?.field}
                  >
                    <LayoutPanelTop className="w-4 text-slate-400" />
                  </AssetSelect>
                </div>
                <div className="w-fit">
                  <div className="p-1 text-xs font-medium">Operator</div>
                  <AssetSelect
                    className="h-7 w-14"
                    titleHide={true}
                    queryKey="operator"
                    titleInput="in / out"
                    selectVal={["in", "out"]}
                    queryVal={val?.operator}
                  >
                    <GitCompare className="w-4 text-slate-400" />
                  </AssetSelect>
                </div>
                <div className="w-full">
                  <div className="p-1 text-xs font-medium">Value</div>
                  <AssetInput
                    className="h-7 w-full"
                    titleHide={true}
                    queryKey="value"
                    titleInput="e.g REG Jawa|REG Bali-NTT"
                    typeData="text"
                    queryVal={val?.value.join("|")}
                  >
                    <Variable className="w-4 text-slate-400" />
                  </AssetInput>
                </div>
                <div>
                  <div className="p-1 text-xs font-medium opacity-0">x</div>
                  <AssetButton
                    className="h-7 w-7"
                    color="danger"
                    active={filter.length == 1 ? "inactive" : "pasive"}
                    type="button"
                    action={() => removeFilter(idx)}
                  >
                    <XCircle />
                  </AssetButton>
                </div>
              </div>
            </motion.div>
          ))}
          <div className="w-full justify-center py-3">
            <AssetButton
              className="h-6 w-full"
              color="dark"
              active="pasive"
              type="button"
              action={addFilter}
            >
              <div className="flex h-15 items-center justify-center">
                Add Filter <PlusCircleIcon className="p-1" />
              </div>
            </AssetButton>
          </div>
        </AnimatePresence>
      </div>
      <div>
        <div className="p-1 text-sm font-medium">Formats</div>
        <AssetSelect
          className="h-7 w-full"
          titleHide={true}
          queryKey="formats"
          titleInput="Select formats"
          selectVal={formatKeys}
          queryVal={actionData?.formats}
          multiple={true}
        >
          <FileSlidersIcon className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div>
        <div className="p-1 text-sm font-medium">Permits</div>
        <AssetSelect
          className="h-7 w-full"
          titleHide={true}
          queryKey="permits"
          titleInput="Select permits"
          selectVal={permitKeys}
          queryVal={actionData?.permits}
          multiple={true}
        >
          <KeyRound className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div className="col-span-1">
        <div className="p-1 text-sm font-medium">Status</div>
        <AssetSelect
          className="h-7 w-full"
          titleHide={true}
          queryKey="status"
          titleInput="Select status"
          selectVal={["active", "passive", "inactive"]}
          queryVal={status}
        >
          <ActivitySquare className="w-4 text-slate-400" />
        </AssetSelect>
      </div>
      <div className="w-full py-1 text-center text-red-600 duration-300">
        {response?.error}
      </div>
      <div className="w-full py-1 text-center font-semibold text-green-600 duration-300">
        {response?.success}
      </div>
      <div>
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
