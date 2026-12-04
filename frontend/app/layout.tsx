import type { Metadata } from "next";
import { geistMono, geistSans, poppins } from "./fonts";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: "ICDA", template: "%s · ICDA" },
  description: "Internal Control Data Analyst dashboard",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${poppins.className} ${geistSans.className} ${geistMono.className} antialiased`}
    >
      <body className="h-full max-h-full min-h-fit w-screen max-w-full bg-slate-200 text-xs text-slate-700">
        {children}
      </body>
    </html>
  );
}
