import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  allowedDevOrigins: [process.env.BACKEND_DOMAIN ?? "http://localhost:8083"],
  experimental: {
    // Upload pemeriksaan manifest: CSV sampai 5 MB, bukti station sampai
    // 5 file x 2 MB (backend memeriksa batas yang sebenarnya)
    serverActions: { bodySizeLimit: "12mb" },
  },
};

export default nextConfig;
