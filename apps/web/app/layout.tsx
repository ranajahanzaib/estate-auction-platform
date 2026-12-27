import type { Metadata } from "next";
import Providers from "./providers";
import "./style.css";
export const metadata: Metadata = {
  title: "LotNight — Estate workspace",
  description: "Estate auction and liquidation workspace",
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
