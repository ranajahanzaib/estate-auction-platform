import type { NextConfig } from "next";
const config: NextConfig = {
  devIndicators: false,
  agentRules: false,
  experimental: { agentUpgrade: false },
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination:
          (process.env.API_URL || "http://localhost:8080") + "/:path*",
      },
      {
        source: "/socket/:path*",
        destination:
          (process.env.API_URL || "http://localhost:8080") + "/ws/:path*",
      },
    ];
  },
};
export default config;
