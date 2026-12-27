"use client";
import { useQuery } from "@tanstack/react-query";
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { api } from "../../../packages/api-client";
type Room = {
  room: string;
  total: number;
  sold: number;
  unsold: number;
  hammer: number;
};
export default function RoomAnalytics({ estateId }: { estateId: string }) {
  const result = useQuery({
    queryKey: ["room-analytics", estateId],
    queryFn: () => api<Room[]>("/estates/" + estateId + "/analytics"),
    enabled: !!estateId,
  });
  if (result.isError) return <p role="alert">Room analytics unavailable.</p>;
  if (!result.data) return null;
  return (
    <section className="panel analytics">
      <h2>Sales by room</h2>
      <div className="chart" aria-hidden="true">
        <ResponsiveContainer width="100%" height={240}>
          <BarChart data={result.data}>
            <CartesianGrid strokeDasharray="3 3" vertical={false} />
            <XAxis dataKey="room" />
            <YAxis allowDecimals={false} />
            <Tooltip />
            <Bar dataKey="sold" fill="#d4b779" radius={[4, 4, 0, 0]} />
            <Bar dataKey="unsold" fill="#74869a" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
      <div className="tableWrap">
        <table>
          <caption>Room sales data</caption>
          <thead>
            <tr>
              {["Room", "Total", "Sold", "Unsold", "Hammer (minor units)"].map(
                (x) => (
                  <th key={x} scope="col">
                    {x}
                  </th>
                ),
              )}
            </tr>
          </thead>
          <tbody>
            {result.data.map((r) => (
              <tr key={r.room}>
                <th scope="row">{r.room}</th>
                <td>{r.total}</td>
                <td>{r.sold}</td>
                <td>{r.unsold}</td>
                <td>{r.hammer}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
