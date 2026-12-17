"use client";

import { ChangeEvent, useEffect, useRef, useState } from "react";
import AssetButton from "./button";
import { CheckCheck, ChevronDown, ListX } from "lucide-react";
import { openDatePicker } from "./date";
import {
  AssetField,
  FIELD_BOX,
  FIELD_BOX_OFF,
  FIELD_LABEL,
  FIELD_PREFIX,
  FIELD_TEXT,
  FieldIcon,
} from "./field";
import { LibFormatNumberToDate } from "@/lib/format";
import { HandleQueryReplace } from "@/lib/query";

// Lebar / posisi dari pemakai; tinggi selalu FIELD_H (kelas h-* dibuang)
const widthOnly = (c?: string) =>
  (c ?? "w-full").replace(/(^|\s)(md:)?h-\d+(\.\d+)?(?=\s|$)/g, " ").trim();

// Kolom isian standar (lihat assets/field.tsx): ikon kiri selalu ada
// (children, atau ikon bawaan per typeData), titleInput = placeholder,
// label = judul di atas (form), prefix = awalan di dalam (toolbar).
export function AssetInput({
  className,
  queryKey,
  queryVal,
  rangeDate,
  titleInput,
  label,
  prefix,
  children,
  needQuery,
  typeData,
  readOnly,
  action,
  actionEnter,
  actionInput,
  stripChars,
}: {
  className?: string;
  queryKey: string;
  queryVal?: string;
  rangeDate?: number[];
  titleInput?: string; // placeholder
  titleHide?: boolean; // tidak dipakai lagi (tidak ada label melayang)
  label?: React.ReactNode;
  prefix?: React.ReactNode;
  children?: React.ReactNode; // ikon
  needQuery?: boolean;
  typeData?: "password" | "text" | "number" | "email" | "hidden" | "date";
  readOnly?: boolean;
  action?: (e: ChangeEvent<HTMLInputElement, Element>) => void;
  actionEnter?: (event: React.KeyboardEvent<HTMLInputElement>) => void;
  actionInput?: (s: string) => string;
  // Regex karakter yang dibuang dari input (default: selain huruf, angka, _ | - @ . spasi /)
  stripChars?: RegExp;
}) {
  const [tmpval, tmpvalSet] = useState(queryVal ? queryVal : "");
  const [queryReplace] = HandleQueryReplace();
  const funcReplace = function (
    e: ChangeEvent<HTMLInputElement, HTMLInputElement>,
  ) {
    if (action) action(e);
    const key = e.target.name;
    const val = e.target.value;

    // Password tidak boleh disanitasi, supaya karakter spesial (!#$%) tetap terkirim
    if (typeData === "password") {
      tmpvalSet(val);
      return;
    }
    const trim = val.replace(stripChars ?? /[^a-zA-Z0-9_|\-|@|.| |\/]/g, "");
    const final = actionInput ? actionInput(trim) : trim;

    // Hanya kata "super" persis yang diubah menjadi key SUPER,
    // bukan semua teks yang mengandung "super" (mis. "superadmin")
    const value = final.toLowerCase() === "super" ? "SUPER" : final;
    tmpvalSet(value);
    if (needQuery) {
      queryReplace({ [key]: value });
    }
  };
  // Ikuti nilai dari URL/prop saat berubah (tanpa effect)
  const [syncedVal, syncedValSet] = useState(queryVal);
  if (queryVal !== syncedVal) {
    syncedValSet(queryVal);
    tmpvalSet(queryVal ? queryVal : "");
  }
  const funcActionEnter = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (actionEnter && event.key === "Enter") {
      event.preventDefault();
      actionEnter(event);
    }
  };
  const isDate = typeData === "date";
  const input = (
    <input
      className={`${FIELD_TEXT} ${isDate && !readOnly ? "cursor-pointer" : ""}`}
      type={typeData}
      name={queryKey}
      value={tmpval}
      placeholder={titleInput}
      aria-label={typeof label === "string" ? undefined : titleInput}
      onChange={(e) => funcReplace(e)}
      onKeyDown={funcActionEnter}
      onClick={(e) => isDate && openDatePicker(e.currentTarget)}
      readOnly={readOnly}
      min={rangeDate && isDate ? LibFormatNumberToDate(rangeDate[0]) : ""}
      max={
        rangeDate && isDate
          ? LibFormatNumberToDate(rangeDate[rangeDate.length - 1])
          : ""
      }
    />
  );
  if (typeData === "hidden") return input;
  return (
    <AssetField
      kind={
        typeData === "date"
          ? "date"
          : typeData === "number"
            ? "number"
            : typeData === "password"
              ? "password"
              : typeData === "email"
                ? "email"
                : "text"
      }
      icon={children}
      label={label}
      prefix={prefix}
      disabled={readOnly}
      className={widthOnly(className)}
    >
      {input}
    </AssetField>
  );
}

export function AssetSelect({
  className,
  queryKey,
  queryVal,
  selectVal,
  multiple,
  titleInput,
  children,
  readOnly,
  needQuery,
  resetQuery,
  label,
  prefix,
}: {
  className?: string;
  queryKey: string;
  queryVal?: string[] | string;
  selectVal?: string[];
  multiple?: boolean;
  titleInput?: string;
  titleHide?: boolean;
  children?: React.ReactNode;
  readOnly?: boolean;
  needQuery?: boolean;
  // Query lain yang ikut di-reset saat nilai berubah (mis. page saat limit diganti)
  resetQuery?: Record<string, string | null>;
  label?: React.ReactNode; // form: di atas kotak
  prefix?: React.ReactNode; // toolbar: awalan di dalam kotak
}) {
  const [index, indexSet] = useState<"z-0" | "z-10" | "z-20">("z-0");
  const [search, searchSet] = useState("");
  const [tmpval, tmpvalSet] = useState<string[]>(
    queryVal ? (Array.isArray(queryVal) ? queryVal : [queryVal]) : [],
  );
  const divRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const timeRef = useRef<NodeJS.Timeout | null>(null);

  // Monitor focus
  useEffect(() => {
    if (index == "z-20") inputRef.current?.focus();
    else inputRef.current?.blur();
  }, [index, search]);

  // Clear index set to zer0
  const clearIndex = () => {
    indexSet((prev) => {
      if (prev === "z-20") return "z-10";
      return "z-0";
    });
    if (timeRef.current) clearTimeout(timeRef.current);
    timeRef.current = setTimeout(async () => {
      searchSet("");
      indexSet("z-0");
    }, 300);
  };

  // Skip if click outside
  useEffect(() => {
    const mousecFnc = (event: MouseEvent) => {
      if (divRef.current && !divRef.current.contains(event.target as Node))
        clearIndex();
    };
    document.addEventListener("mousedown", mousecFnc);
    return () => document.removeEventListener("mousedown", mousecFnc);
  }, []);

  // Handle input search
  const change = (e: ChangeEvent<HTMLInputElement, HTMLInputElement>) => {
    searchSet(e.target.value.toUpperCase());
  };

  // Manage indexing
  const xclick = () => {
    if (index == "z-0") {
      indexSet("z-20");
    } else clearIndex();
  };
  const xfocus = () => {
    if (index === "z-0") indexSet("z-20");
  };

  // Ikuti nilai dari URL/prop saat berubah (tanpa effect)
  const [syncedVal, syncedValSet] = useState(queryVal);
  if (queryVal !== syncedVal) {
    syncedValSet(queryVal);
    tmpvalSet(
      queryVal ? (Array.isArray(queryVal) ? queryVal : [queryVal]) : [],
    );
  }

  // Handle array
  const [queryReplace] = HandleQueryReplace();
  const select = (value: string | string[], remove?: boolean) => {
    searchSet("");
    if (multiple) {
      if (index == "z-20") inputRef.current?.focus();
      tmpvalSet((prev) => {
        // value berupa array
        if (Array.isArray(value)) {
          if (remove) {
            return prev.filter((item) => !value.includes(item));
          }
          return [...new Set([...prev, ...value])];
        }

        // value berupa string → toggle
        if (prev.includes(value)) {
          return prev.filter((item) => item !== value);
        }
        return [...prev, value];
      });
      return;
    }

    // single select
    if (!Array.isArray(value)) {
      tmpvalSet([value]);
      if (needQuery) queryReplace({ ...resetQuery, [queryKey]: value });
      clearIndex();
    }
  };

  // Pilihan yang tampil = hasil cari (dihitung, bukan state)
  const tmpselect = !selectVal
    ? []
    : search === ""
      ? selectVal
      : selectVal.filter((item) => item.toUpperCase().includes(search));

  const shown =
    search ||
    (tmpval.length > 1 ? `${tmpval.length} selected` : tmpval.join(""));
  return (
    <div className={`relative ${widthOnly(className)} ${index}`} ref={divRef}>
      {label && <span className={`${FIELD_LABEL} mb-1 block`}>{label}</span>}
      <div
        className={`relative z-10 ${FIELD_BOX} cursor-pointer ${readOnly ? FIELD_BOX_OFF : ""} ${index === "z-20" ? "ring-2 ring-sky-600" : ""}`}
        onClick={xclick}
      >
        <input
          ref={inputRef}
          type="text"
          className="absolute h-0 w-0 opacity-0"
          value={search}
          onChange={change}
          onFocus={xfocus}
          aria-label={titleInput}
        />
        {tmpval.map((val, idx) => (
          <input name={queryKey} type="hidden" value={val} key={idx} />
        ))}
        <FieldIcon kind="select" icon={children} />
        {prefix && <span className={FIELD_PREFIX}>{prefix}</span>}
        <span
          className={`min-w-0 flex-1 truncate text-sm ${shown ? "font-medium text-slate-800" : "text-slate-400"}`}
        >
          {shown || titleInput}
        </span>
        {multiple ? (
          <span
            className="-mr-2.5 flex h-full shrink-0 gap-0.5 py-0.5 pr-0.5"
            onClick={(e) => e.stopPropagation()}
          >
            <AssetButton
              className="aspect-square h-full"
              active="inactive"
              color="dark"
              type="button"
              action={() => select(tmpselect)}
            >
              <CheckCheck className="h-4 w-4" />
            </AssetButton>
            <AssetButton
              className="aspect-square h-full"
              active="inactive"
              color="dark"
              type="button"
              action={() => select(tmpselect, true)}
            >
              <ListX className="h-4 w-4" />
            </AssetButton>
          </span>
        ) : (
          <ChevronDown
            className={`h-4 w-4 shrink-0 text-slate-500 duration-200 ${index === "z-20" ? "rotate-180" : ""}`}
            aria-hidden="true"
          />
        )}
      </div>
      {/* Daftar pilihan: tinggi mengikuti isi (maks 14rem), boleh lebih lebar
          dari kotaknya (kotak kecil, mis. operator) tapi tidak melebihi layar */}
      <div
        className={`absolute top-full left-0 z-0 mt-1 min-w-full select-none ${
          index == "z-20"
            ? "visible opacity-100"
            : "pointer-events-none invisible opacity-0"
        } duration-200`}
      >
        <div className="flex max-h-56 w-max max-w-[min(20rem,90vw)] min-w-full flex-col gap-0.5 overflow-y-auto rounded-xl bg-white p-1 shadow-lg ring-1 ring-slate-200">
          {tmpselect.length === 0 && (
            <span className="px-2 py-1.5 text-xs text-slate-400">No match</span>
          )}
          {tmpselect.map((val, idx) => (
            <label key={idx}>
              <input
                type="checkbox"
                id={`checkbox-${idx}`}
                checked={tmpval.includes(val)}
                onChange={() => select(val)}
                className="hidden"
              />
              <AssetButton
                className="flex min-h-8 w-full items-center px-2 py-1 text-left"
                color="dark"
                type="button"
                active={tmpval.includes(val) ? "active" : "inactive"}
                action={() => {
                  divRef.current
                    ?.querySelector<HTMLInputElement>(`#checkbox-${idx}`)
                    ?.click();
                }}
              >
                <span className="font-semibold">{val}</span>
              </AssetButton>
            </label>
          ))}
        </div>
      </div>
    </div>
  );
}
