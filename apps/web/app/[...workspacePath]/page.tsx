import Admin from "../admin";
import Labels from "../labels";
import Workspace from "../workspace";
const sections: Record<string, string> = {
  dashboard: "Overview",
  estates: "Estates",
  catalog: "Inventory",
  auction: "Live auction",
  "control-room": "Live auction",
  invoices: "Invoices",
  payments: "Invoices",
  pickups: "Pickups",
  reports: "Reports",
  disposition: "Reports",
  rooms: "Inventory",
};
export default async function WorkspacePage({
  params,
}: {
  params: Promise<{ workspacePath?: string[] }>;
}) {
  const p = (await params).workspacePath || [];
  if (p[0] === "admin") return <Admin section={p[1] || "health"} />;
  const id = p[0] === "estates" && p.length > 1 ? p[1] : undefined;
  if (p[0] === "estates" && p[2] === "labels")
    return <Labels estateId={id || ""} />;
  const section = sections[p[2] || p[0]] || "Overview";
  return <Workspace initialEstate={id} initialSection={section} />;
}
