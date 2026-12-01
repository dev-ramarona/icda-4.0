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
        params={param}
        nowParams={config || regions[0]}
        title="Region"
      />
    </div>
  );
}
