import { backendFetch, backendQuery } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import {
  CargoInitialType,
  CargoInsightType,
  CargoRowType,
  queryCargoType,
} from "./model";

const emptyMetric = { flight: 0, awb: 0, cw: 0, rev: 0, yield: 0 };

// Airline, region, dan tanggal yang punya data kargo (sudah difilter role)
export async function CargoInitial(): Promise<CargoInitialType> {
  const token = await getAccessToken();
  const res = await backendFetch<CargoInitialType>(
    `/icda/v1/flight/cargo/initials`,
    { accessToken: token },
  );
  if (!res.ok) return { airlines: [], regions: [], dates: [] };
  return {
    airlines: res.data.airlines ?? [],
    regions: res.data.regions ?? [],
    dates: res.data.dates ?? [],
  };
}

export async function CargoInsight(
  querys: queryCargoType,
  initial: CargoInitialType,
): Promise<CargoInsightType> {
  const empty: CargoInsightType = {
    kpi: { date: 0, now: emptyMetric, prev: emptyMetric, days: 0 },
    trend: [],
    trend_period: "daily",
    routes: [],
    time_bucket: { daily: [], monthly: [] },
  };
  const token = await getAccessToken();
  const query = backendQuery({
    date_operating: querys.insight_dot,
    airline: querys.airline_insight || initial.airlines[0],
    region: querys.region_insight || initial.regions[0],
    trend_period: querys.trend_period,
  });
  const res = await backendFetch<CargoInsightType>(
    `/icda/v1/flight/cargo/insight${query}`,
    { accessToken: token },
  );
  if (!res.ok) return empty;
  const data = res.data;
  return {
    ...empty,
    ...data,
    kpi: {
      ...empty.kpi,
      ...data.kpi,
      now: { ...emptyMetric, ...data.kpi?.now },
      prev: { ...emptyMetric, ...data.kpi?.prev },
    },
    time_bucket: {
      daily: data.time_bucket?.daily ?? [],
      monthly: data.time_bucket?.monthly ?? [],
    },
  };
}

export async function CargoAgregates(querys: queryCargoType) {
  const token = await getAccessToken();
  const empty: LibRespage<CargoRowType[]> = { data: [], total: 0 };
  const query = backendQuery({
    page: querys.page || 1,
    limit: querys.limit || 10,
    date_start: querys.dot_start_agregate,
    date_end: querys.dot_end_agregate,
    airline: querys.airline_agregate,
    flight_number: querys.flight_number_agregate,
    departure: querys.departure_agregate,
    route: querys.route_agregate,
  });
  const res = await backendFetch<{ agregates: LibRespage<CargoRowType[]> }>(
    `/icda/v1/flight/cargo/agregates${query}`,
    { accessToken: token },
  );
  if (!res.ok) return empty;
  return {
    data: res.data.agregates?.data ?? [],
    total: res.data.agregates?.total ?? 0,
  };
}
