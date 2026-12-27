"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
export default function Admin({ section }: { section: string }) {
  const [data, setData] = useState<
      Record<string, unknown>[] | Record<string, unknown> | null
    >(null),
    [err, setErr] = useState(""),
    [version, setVersion] = useState(0);
  const allowed = ["health", "organizations", "users", "audit-log"];
  const current = allowed.includes(section) ? section : "health";
  useEffect(() => {
    fetch("/api/admin/" + current)
      .then((r) => {
        if (!r.ok) throw Error("Administrator access required");
        return r.json();
      })
      .then((v) => {
        setData(v);
        setErr("");
      })
      .catch((e) => {
        setErr(String(e));
        setData(null);
      });
  }, [current, version]);
  async function post(path: string, body: unknown) {
    const r = await fetch("/api/admin/" + path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!r.ok) {
      setErr(await r.text());
      return;
    }
    setVersion((v) => v + 1);
  }
  return (
    <main className="storeMain">
      <div className="heading">
        <h1>Instance administration</h1>
        <Link href="/" className="secondary">
          Workspace
        </Link>
      </div>
      <nav className="heroLinks">
        {allowed.map((s) => (
          <Link className="secondary" key={s} href={"/admin/" + s}>
            {s}
          </Link>
        ))}
      </nav>
      <div className="panel">
        <h2>{current}</h2>
        {err && <p role="alert">{err}</p>}
        {Array.isArray(data) ? (
          data.map((row, i) => (
            <div className="listRow" key={i}>
              <pre>{JSON.stringify(row, null, 2)}</pre>
              {current === "users" && (
                <button
                  className="secondary"
                  onClick={() => {
                    if (confirm("Change account suspension?"))
                      void post("suspend", {
                        User: row.id,
                        Suspended: !row.suspended,
                      });
                  }}
                >
                  {row.suspended ? "Reactivate" : "Suspend"}
                </button>
              )}
            </div>
          ))
        ) : (
          <pre>{JSON.stringify(data, null, 2)}</pre>
        )}
        {current === "organizations" && (
          <form
            className="opsForm"
            onSubmit={(e) => {
              e.preventDefault();
              void post("organizations", {
                Name: new FormData(e.currentTarget).get("name"),
              });
            }}
          >
            <label>
              Organization name
              <input name="name" required />
            </label>
            <button className="primary">Create organization</button>
          </form>
        )}
      </div>
    </main>
  );
}
