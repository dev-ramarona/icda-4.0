import { AssetLayoutFix } from "@/assets/layout";
import { AssetSelect } from "@/assets/input";
import { ALL_ROUTES } from "../../models/model";
import Switch, { modelSwitch } from "@/assets/switch";
import {
  Feather,
  Plane,
  LucideLuggage,
  PlaneTakeoff,
  Rocket,
  Route,
  CircleArrowRightIcon,
} from "lucide-react";

export function SwitchInsightAirline({
  config,
  airlines,
}: {
  config: string;
  airlines: string[];
}) {
  const iconAirlines: Record<string, modelSwitch> = {
    JT: { link: "JT", title: "Lion Air", icon: Plane },
    ID: { link: "ID", title: "Batik Air", icon: PlaneTakeoff },
    IW: { link: "IW", title: "Wing Air", icon: Feather },
    IU: { link: "IU", title: "Super Air Jet", icon: Rocket },
    OD: { link: "OD", title: "Malindo Air", icon: Route },
    SL: { link: "SL", title: "Thai Lion Air", icon: LucideLuggage },
  };
  // Kode airline yang belum terdaftar tetap tampil (sebelumnya bikin crash)
  const param: modelSwitch[] = airlines.map(
    (val) => iconAirlines[val] ?? { link: val, title: val, icon: Plane },
  );
  if (param.length === 0) return null;
  return (
    <div className="w-full">
      <Switch
        query={"airline_insight"}
        resetQuery={{ route_insight: null }}
        params={param}
        nowParams={config || param[0].link}
        title="Airline"
      />
    </div>
  );
}

export function SwitchInsightRegion({
  config,
  regions,
}: {
  config: string;
  regions: string[];
}) {
  const param: modelSwitch[] = regions.map((val) => ({
    title: val,
    icon: CircleArrowRightIcon,
    link: val,
  }));
  if (param.length === 0) return null;
  return (
    <div className="w-full">
      <Switch
        query={"region_insight"}
        resetQuery={{ route_insight: null }}
        params={param}
        nowParams={config || regions[0]}
        title="Region"
      />
    </div>
  );
}

// Pilihan route insight (daftar bisa ratusan, jadi dropdown dengan pencarian)
export function SwitchInsightRoute({
  config,
  routes,
}: {
  config: string;
  routes: string[];
}) {
  if (routes.length === 0 && !config) return null;
  const value = config && config !== ALL_ROUTES ? config : ALL_ROUTES;
  return (
    <div className="mx-auto flex w-full max-w-sm flex-col items-center gap-1">
      <AssetLayoutFix className="w-full">
        <AssetSelect
          className="h-9 w-full"
          queryKey="route_insight"
          titleInput="Route"
          selectVal={[ALL_ROUTES, ...routes]}
          queryVal={value}
          needQuery={true}
        >
          <Route className="text-slate-400" />
        </AssetSelect>
      </AssetLayoutFix>
      <div className="text-center text-xs text-slate-500">
        {value === ALL_ROUTES
          ? "Type to search a route (e.g. CGK-DPS)"
          : `Showing ${value} only · best / worst ranks its flight numbers`}
      </div>
    </div>
  );
}
