"use client";
import { useEffect, useState } from "react";
type Lot = { id: string; number: number; title: string; room: string };
export default function Labels({ estateId }: { estateId: string }) {
  const [lots, setLots] = useState<Lot[]>([]),
    [err, setErr] = useState(""),
    [size, setSize] = useState("letter");
  useEffect(() => {
    fetch("/api/estates/" + estateId)
      .then((r) => {
        if (!r.ok) throw Error("Estate unavailable");
        return r.json();
      })
      .then((d) => {
        const id = new URLSearchParams(location.search).get("lot");
        setLots((d.lots as Lot[]).filter((l) => !id || l.id === id));
      })
      .catch((e) => setErr(String(e)));
  }, [estateId]);
  return (
    <main className="labels">
      <div className="labelTools">
        <h1>Inventory labels</h1>
        <select
          value={size}
          onChange={(e) => setSize(e.target.value)}
          aria-label="Paper size"
        >
          <option value="letter">US Letter</option>
          <option value="A4">A4</option>
          <option value="label">Label printer</option>
        </select>
        <button className="primary" onClick={() => window.print()}>
          Print labels
        </button>
      </div>
      <style>
        {"@page { size: " +
          (size === "label" ? "100mm 50mm" : size === "A4" ? "A4" : "letter") +
          "; margin: 8mm; }"}
      </style>
      {err && <p role="alert">{err}</p>}
      <div className={"labelGrid " + (size === "label" ? "labelPrinter" : "")}>
        {lots.map((l) => (
          <article className="printLabel" key={l.id}>
            <div>
              <b>Lot {String(l.number).padStart(3, "0")}</b>
              <h2>{l.title}</h2>
              <p>{l.room}</p>
            </div>
            <img
              src={"/api/lots/" + l.id + "/label-qr"}
              alt={"QR code for lot " + l.number}
            />
          </article>
        ))}
      </div>
    </main>
  );
}
