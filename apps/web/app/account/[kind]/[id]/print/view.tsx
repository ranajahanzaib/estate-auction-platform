"use client";
import { useEffect, useState } from "react";
import { api } from "../../../../../../../packages/api-client";
type Item = { number: number; title: string; amount?: number };
type Document = {
  estate_title: string;
  status?: string;
  hammer?: number;
  premium?: number;
  tax?: number;
  currency?: string;
  starts_at?: string;
  address?: string;
  instructions?: string;
  items: Item[];
};
export default function DocumentPrint({
  kind,
  id,
}: {
  kind: string;
  id: string;
}) {
  const [doc, setDoc] = useState<Document | null>(null),
    [err, setErr] = useState("");
  useEffect(() => {
    if (!["invoices", "pickups"].includes(kind)) {
      setErr("Document unavailable.");
      return;
    }
    api<Document>("/account/" + kind + "/" + id)
      .then(setDoc)
      .catch((e) => setErr(String(e)));
  }, [kind, id]);
  const money = (n: number) =>
    new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: doc?.currency || "USD",
    }).format(n / 100);
  return (
    <main className="labels">
      <div className="labelTools">
        <button
          className="primary"
          onClick={() => window.print()}
          disabled={!doc}
        >
          Print / save PDF
        </button>
      </div>
      {err && <p role="alert">{err}</p>}
      {doc && (
        <article className="panel">
          <p>LotNight</p>
          <h1>
            {kind === "pickups"
              ? "Pickup confirmation"
              : doc.status === "paid"
                ? "Payment receipt"
                : "Invoice"}
          </h1>
          <h2>{doc.estate_title}</h2>
          <p>Reference {id}</p>
          {doc.starts_at && <p>{new Date(doc.starts_at).toLocaleString()}</p>}
          {doc.address && <p>{doc.address}</p>}
          {doc.instructions && <p>{doc.instructions}</p>}
          {kind === "pickups" && (
            <img
              width="160"
              height="160"
              src={"/api/account/pickups/" + id + "/qr"}
              alt="Pickup pass QR code"
            />
          )}
          <table>
            <thead>
              <tr>
                <th>Lot</th>
                <th>Item</th>
                {kind === "invoices" && <th>Hammer</th>}
              </tr>
            </thead>
            <tbody>
              {doc.items.map((i) => (
                <tr key={i.number}>
                  <td>{i.number}</td>
                  <td>{i.title}</td>
                  {kind === "invoices" && <td>{money(i.amount || 0)}</td>}
                </tr>
              ))}
            </tbody>
          </table>
          {kind === "invoices" && (
            <>
              <p>Hammer {money(doc.hammer || 0)}</p>
              <p>Premium {money(doc.premium || 0)}</p>
              <p>Tax {money(doc.tax || 0)}</p>
              <strong>
                Total{" "}
                {money((doc.hammer || 0) + (doc.premium || 0) + (doc.tax || 0))}{" "}
                · {doc.status}
              </strong>
            </>
          )}
        </article>
      )}
    </main>
  );
}
