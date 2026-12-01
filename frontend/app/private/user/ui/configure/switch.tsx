"use client";

import Switch, { modelSwitch } from "@/assets/switch";
import { KeyRound, TableProperties, UserCog, UserShield } from "lucide-react";

// tabs = tab yang boleh dilihat user (sudah dicek permit di server)
export default function SwitchConfigure({
  config,
  tabs,
}: {
  config: string;
  tabs: string[];
}) {
  const param: modelSwitch[] = [
    { title: "Accounts View", link: "accounts", icon: UserCog },
    { title: "Roles View", link: "roles", icon: UserShield },
    { title: "Formats View", link: "formats", icon: TableProperties },
    { title: "Permits View", link: "permits", icon: KeyRound },
  ].filter((item) => tabs.includes(item.link));
  return (
    <div className="w-full">
      <Switch params={param} nowParams={config || tabs[0]} query="config" />
    </div>
  );
}
