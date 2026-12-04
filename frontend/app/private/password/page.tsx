import HeaderAsset from "@/assets/header";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import FormPassword from "./form";

export const metadata = { title: "Change password" };

// Ganti password. Akun passive diarahkan ke sini oleh middleware.
export default async function Page() {
  const token = await verifyAccessToken(await getAccessToken());
  const mustchange = token.mustchange === true;
  return (
    <main className="h-full">
      <HeaderAsset
        icon="password"
        crumbs={[{ label: "Change password" }]}
        title="Change password"
        desc={
          mustchange
            ? "Set a new password to activate your account"
            : "Update your login password"
        }
      />
      <div className="px-6 py-10">
        <FormPassword mustchange={mustchange} />
      </div>
    </main>
  );
}
