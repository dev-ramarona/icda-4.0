import {
  ListAccounts,
  ListRoles,
  ListFormats,
  ListPermits,
  ListKeyRoles,
  ListKeyFormats,
  ListKeyPermits,
  ListMenus,
  CountAccounts,
} from "../../handlers/user";
import Configure from "./configure";
import { queryUserType } from "../../models/model";
import { LibHasPermit, PermitUser } from "@/lib/permit";

// Tab konfigurasi -> sub permit di menu USER
export const ConfigSub: Record<string, string> = {
  accounts: "ACCOUNT",
  roles: "ROLE",
  formats: "FORMAT",
  permits: "PERMIT",
};

export default async function FetchConfigure({
  querys,
  permitkey,
}: {
  querys: queryUserType;
  permitkey: string[];
}) {
  // Hanya tab yang boleh dilihat. Tanpa satu pun, bagian ini disembunyikan.
  const tabs = Object.keys(ConfigSub).filter((tab) =>
    LibHasPermit(permitkey, PermitUser.view(ConfigSub[tab])),
  );
  if (tabs.length === 0) return null;
  const config = tabs.includes(querys.config) ? querys.config : tabs[0];
  querys = { ...querys, config };
  const can = (make: (sub: string) => string) =>
    LibHasPermit(permitkey, make(ConfigSub[config]));

  // Semua request dijalankan paralel
  const onAccounts = config === "accounts";
  const [
    resAccounts,
    resRoles,
    resFormats,
    resPermits,
    keyRoles,
    keyFormats,
    keyPermits,
    menus,
    countAccounts,
  ] = await Promise.all([
    ListAccounts(querys),
    ListRoles(querys),
    ListFormats(querys),
    ListPermits(querys),
    ListKeyRoles(),
    ListKeyFormats(),
    ListKeyPermits(),
    config === "formats" || config === "permits"
      ? ListMenus()
      : Promise.resolve([]),
    onAccounts ? Promise.resolve(-1) : CountAccounts(),
  ]);

  return (
    <Configure
      dataAccounts={resAccounts.data}
      dataRoles={resRoles.data}
      dataFormats={resFormats.data}
      dataPermits={resPermits.data}
      totalAccounts={resAccounts.total}
      totalRoles={resRoles.total}
      totalFormats={resFormats.total}
      totalPermits={resPermits.total}
      keyRoles={keyRoles}
      keyFormats={keyFormats}
      keyPermits={keyPermits}
      menus={menus}
      countAccounts={onAccounts ? resAccounts.total : countAccounts}
      querys={querys}
      tabs={tabs}
      canCreate={can(PermitUser.create)}
      canUpdate={can(PermitUser.update)}
      canDownload={can(PermitUser.download)}
    />
  );
}
