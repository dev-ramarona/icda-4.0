"use client";
import { AssetInput, AssetSelect } from "@/assets/input";
import {
  STRIP_ACCESS_KEY,
  STRIP_ACCESS_NAME,
  STRIP_ACCESS_SEGMENT,
  toAccessKey,
  STRIP_FREE_TEXT,
} from "@/lib/format";
import AssetButton from "@/assets/button";
import {
  ChangeEvent,
  useActionState,
  useEffect,
  useRef,
  useState,
} from "react";
import { formatsType, menusType } from "../../models/model";
import { ActionFormat, actionState } from "../../handlers/action";
import AssetForm from "@/assets/form";
import {
  ActivitySquare,
  Columns3,
  FileKey,
  FileText,
  Heading,
  Boxes,
  ListTree,
  PlusCircleIcon,
  XCircleIcon,
} from "lucide-react";
import { Reorder } from "motion/react";
import { menuSubOptions } from "../../utils/search";

export default function FormFormats({
  actionSet,
  actionData,
  menus,
}: {
  actionSet: React.Dispatch<React.SetStateAction<formatsType | undefined>>;
  actionData?: formatsType;
  menus: menusType[];
}) {
  // Action
  const ActionInit: actionState = {};
  const [actionState, actionForm, actionPending] = useActionState(
    ActionFormat,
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

  // Label dari data; status & field di-reset tiap form dibuka (data berubah)
  const label = actionData?.createn ? "Create Format" : "Update Format";
  const [status, statusSet] = useState<string>("active");
  const [field, fieldSet] = useState("");
  const [fields, fieldsSet] = useState<string[]>([]);
  const [opened, openedSet] = useState(actionData);
  if (actionData !== opened) {
    openedSet(actionData);
    statusSet(actionData?.status || "active");
    fieldsSet(actionData?.fields ?? []);
    fieldSet("");
  }

  // Sebelumnya karakter terakhir tidak bisa dihapus karena nilai kosong diabaikan
  const addField = (e: ChangeEvent<HTMLInputElement, Element>) => {
    fieldSet(e.currentTarget.value.replaceAll(" ", "_"));
  };
  const addFields = () => {
    fieldsSet((prev) => {
      if (field.length > 0 && !prev.includes(field)) return [...prev, field];
      return prev;
    });
    fieldSet("");
  };
  const removeField = (val: string) =>
    fieldsSet((prev) => prev.filter((item) => item !== val));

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
      {/* Key = FMT:<MENU>:<SUB>:<MODULE>:<NAMA>; saat create cukup isi nama */}
      {actionData?.createn ? (
        <div>
          <div className="pb-1 text-xs font-semibold text-slate-600">
            Format name
          </div>
          <AssetInput
            className="h-7 w-full"
            queryKey="format_name"
            stripChars={STRIP_ACCESS_NAME}
            actionInput={toAccessKey}
            titleInput="Last key segment, e.g INFANT → FMT:FLIGHT:MANIFEST:DETAIL:INFANT"
            typeData="text"
          >
            <FileKey className="w-4 text-slate-400" />
          </AssetInput>
        </div>
      ) : (
        <div>
          <div className="pb-1 text-xs font-semibold text-slate-600">
            Format key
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
            <FileKey className="w-4 text-slate-400" />
          </AssetInput>
        </div>
      )}
      <div>
        <div className="pb-1 text-xs font-semibold text-slate-600">
          Format title
        </div>
        <AssetInput
          className="h-7 w-full"
          queryKey="title"
          stripChars={STRIP_FREE_TEXT}
          titleInput="e.g Revenue report"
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
          titleInput="Which data and columns this format shows"
          typeData="text"
          queryVal={actionData?.description}
        >
          <FileText className="w-4 text-slate-400" />
        </AssetInput>
      </div>
      <div className="flex gap-3">
        <div className="w-full">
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
          >
            <ListTree className="w-4 text-slate-400" />
          </AssetSelect>
        </div>
        <div className="w-full">
          <div className="pb-1 text-xs font-semibold text-slate-600">
            Module
          </div>
          <AssetInput
            className="h-7 w-full"
            queryKey="module"
            stripChars={STRIP_ACCESS_SEGMENT}
            actionInput={toAccessKey}
            titleInput="e.g DETAIL / AGGREGATES"
            typeData="text"
            queryVal={actionData?.module}
          >
            <Boxes className="w-4 text-slate-400" />
          </AssetInput>
        </div>
      </div>
      <div>
        <div className="flex gap-3">
          <div className="w-full">
            <div className="pb-1 text-xs font-semibold text-slate-600">
              Fields
            </div>
            <AssetInput
              className="h-7 w-full"
              queryKey="field"
              titleInput="Field name, press Enter to add"
              typeData="text"
              queryVal={field}
              action={addField}
              actionEnter={addFields}
            >
              <Columns3 className="w-4 text-slate-400" />
            </AssetInput>
          </div>
          <div>
            <div className="p-1 text-sm font-medium opacity-0">x</div>
            <AssetButton
              className="h-7 w-7"
              color="dark"
              active={"pasive"}
              type="button"
              action={() => addFields()}
            >
              <PlusCircleIcon />
            </AssetButton>
          </div>
        </div>
        <div className="flex flex-wrap items-center justify-center gap-2 pt-2">
          <Reorder.Group
            axis="xy"
            values={fields}
            onReorder={fieldsSet}
            className="flex flex-wrap justify-center gap-1.5 pb-3"
          >
            {fields.map((val, idx) => (
              <Reorder.Item key={val} value={val}>
                <div className="rounded-lg bg-white px-2.5 py-1.5 text-sm ring-1 ring-slate-200">
                  <div className="flex items-center">
                    <AssetInput
                      className="hidden"
                      typeData="hidden"
                      queryKey="fields"
                      queryVal={val}
                    />
                    <span className="pr-1">{idx + 1}.</span>
                    <span>{val}</span>
                    <XCircleIcon
                      className="pl-1 text-slate-500 duration-300 hover:scale-110"
                      onClick={() => removeField(val)}
                    />
                  </div>
                </div>
              </Reorder.Item>
            ))}
          </Reorder.Group>
        </div>
      </div>
      <div className="">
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
      <div className="w-full py-1 text-center text-red-600 duration-300">
        {response?.error}
      </div>
      <div className="w-full py-1 text-center font-semibold text-green-600 duration-300">
        {response?.success}
      </div>
      <div className="">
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
