"use client";
import { useCallback, useEffect, useState } from "react";
import { api } from "../../../packages/api-client";
import { currencyFormatter } from "../../../packages/config";
import { Button } from "../../../packages/ui/button";
type Lot = {
  id: string;
  number: number;
  title: string;
  description: string;
  room: string;
  condition: string;
  image: string;
  images?: string[];
  opening: number;
  increment: number;
  price: number;
  state: string;
  deadline: string | null;
};
type Snapshot = {
  estate: {
    id: string;
    title: string;
    terms: string;
    premium_bps: number;
    tax_bps: number;
    demo: boolean;
  };
  lots: Lot[];
  serverTime: string;
};
export default function BidderRoom({
  estateId,
  onBack,
}: {
  estateId: string;
  onBack: () => void;
}) {
  const [data, setData] = useState<Snapshot | null>(null),
    [user, setUser] = useState<{ id: string } | null>(null),
    [selected, setSelected] = useState(""),
    [photo, setPhoto] = useState(0),
    [connected, setConnected] = useState(false),
    [offset, setOffset] = useState(0),
    [now, setNow] = useState(0),
    [err, setErr] = useState(""),
    [registered, setRegistered] = useState(false),
    [pending, setPending] = useState(false),
    [mode, setMode] = useState<"login" | "register" | "sale" | "bid" | null>(
      null,
    ),
    [leading, setLeading] = useState(false),
    [events, setEvents] = useState<
      { seq: number; price: number; created_at: string }[]
    >([]);
  const load = useCallback(async () => {
    const d = await api<Snapshot>("/estates/" + estateId);
    setData(d);
    setOffset(Date.parse(d.serverTime) - Date.now());
    return d;
  }, [estateId]);
  const identify = useCallback(async () => {
    const u = await api<{ id: string } | null>("/me");
    setUser(u);
    if (u) {
      const registrations = await api<{ estate: string; approved: boolean }[]>(
        "/account/registrations",
      );
      const entry = registrations.find((r) => r.estate === estateId);
      setRegistered(Boolean(entry?.approved));
      setPending(Boolean(entry && !entry.approved));
    }
  }, [estateId]);
  useEffect(() => {
    void load().catch((e) => setErr(String(e)));
    void identify().catch((e) => setErr(String(e)));
  }, [load, identify]);
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);
  useEffect(() => {
    if (!registered || !user) return;
    let stopped = false,
      ws: WebSocket,
      timeout: ReturnType<typeof setTimeout>,
      revision = 0;
    const connect = () => {
      if (stopped) return;
      ws = new WebSocket(
        (location.protocol === "https:" ? "wss:" : "ws:") +
          "//" +
          location.host +
          "/socket/" +
          estateId,
      );
      ws.onmessage = () => {
        const current = ++revision;
        void load()
          .then(() => {
            if (
              !stopped &&
              current === revision &&
              ws.readyState === WebSocket.OPEN
            )
              setConnected(true);
          })
          .catch(() => setConnected(false));
      };
      ws.onclose = () => {
        revision++;
        setConnected(false);
        if (!stopped) timeout = setTimeout(connect, 2500);
      };
      ws.onerror = () => ws.close();
    };
    connect();
    return () => {
      stopped = true;
      clearTimeout(timeout);
      ws?.close();
      setConnected(false);
    };
  }, [estateId, registered, user, load]);
  const lot =
    data?.lots.find((l) => l.id === selected) ||
    data?.lots.find((l) => ["OPEN", "EXTENDED"].includes(l.state)) ||
    data?.lots[0];
  const lotId = lot?.id,
    price = lot?.price;
  useEffect(() => {
    if (!lotId) return;
    let cancelled = false;
    const read = () =>
      api<{
        leading: boolean;
        events: { seq: number; price: number; created_at: string }[];
      }>("/lots/" + lotId + "/activity")
        .then((v) => {
          if (!cancelled) {
            setLeading(v.leading);
            setEvents(v.events);
          }
        })
        .catch(() => {});
    void read();
    return () => {
      cancelled = true;
    };
  }, [lotId, price, user]);
  const act = async (fn: () => Promise<unknown>) => {
    try {
      await fn();
      setErr("");
      setMode(null);
    } catch (e) {
      setErr(String(e));
    }
  };
  const money = (v: number) => currencyFormatter().format(v / 100);
  const minimum = lot
    ? lot.price
      ? lot.price + lot.increment
      : lot.opening
    : 0;
  return (
    <main className="storeMain">
      <button className="secondary" onClick={onBack}>
        Back to storefront
      </button>
      <div className="heading">
        <div>
          <div className="eyebrow">
            <span className="goldline" /> Auction room
          </div>
          <h1>{data?.estate.title || "Auction room"}</h1>
          <p>
            {registered
              ? connected
                ? "Connected to auction server"
                : "Reconnecting to auction server"
              : pending
                ? "Awaiting operator approval"
                : "Register to participate"}
          </p>
        </div>
        <button
          className="secondary"
          disabled={registered || pending}
          onClick={() => setMode(user ? "sale" : "login")}
        >
          {registered
            ? "Registered"
            : pending
              ? "Approval pending"
              : user
                ? "Register for sale"
                : "Sign in"}
        </button>
      </div>
      {err && <p role="alert">{err}</p>}
      {lot && data && (
        <div className="liveGrid">
          <div className="panel queue">
            <h3>Lot sequence</h3>
            {data.lots.map((l) => (
              <button
                className={"listRow " + (lot.id === l.id ? "highlight" : "")}
                key={l.id}
                onClick={() => {
                  setSelected(l.id);
                  setPhoto(0);
                }}
              >
                <span>
                  {l.number}. {l.title}
                </span>
                <small>{l.state}</small>
              </button>
            ))}
          </div>
          <div className="panel livePhoto">
            <img
              src={lot.images?.[photo] || lot.image || "/estate.jpg"}
              alt={lot.title + " photograph " + (photo + 1)}
            />
            {Boolean(lot.images && lot.images.length > 1) && (
              <div className="photoChoices">
                {lot.images?.map((url, i) => (
                  <button
                    key={url}
                    className="secondary"
                    aria-label={"Show photograph " + (i + 1)}
                    aria-pressed={photo === i}
                    onClick={() => setPhoto(i)}
                  >
                    <img src={url} alt="" />
                  </button>
                ))}
              </div>
            )}
            <div>
              <small>
                Lot {lot.number} · {lot.room}
              </small>
              <h2>{lot.title}</h2>
              <p>{lot.description}</p>
              <h3>Condition</h3>
              <p>{lot.condition}</p>
              {user && (
                <button
                  className="secondary"
                  onClick={() =>
                    void act(() =>
                      api("/lots/" + lot.id + "/watch", { Watching: true }),
                    )
                  }
                >
                  Add to watchlist
                </button>
              )}
            </div>
          </div>
          <div className="panel bidPanel">
            <span className="pill">{lot.state}</span>
            <h3>Time remaining</h3>
            <strong className="timer">
              {lot.deadline && now
                ? Math.max(
                    0,
                    Math.ceil((Date.parse(lot.deadline) - now - offset) / 1000),
                  ) + "s"
                : "—"}
            </strong>
            <h3>Current bid</h3>
            <strong>{money(lot.price)}</strong>
            {leading && <p>You are leading</p>}
            <p>Next minimum {money(minimum)}</p>
            <p>
              Estimated total at minimum{" "}
              {money(
                minimum +
                  Math.round((minimum * data.estate.premium_bps) / 10000) +
                  Math.round(
                    ((minimum + (minimum * data.estate.premium_bps) / 10000) *
                      data.estate.tax_bps) /
                      10000,
                  ),
              )}
            </p>
            <button
              className="primary"
              disabled={
                !connected ||
                !now ||
                !lot.deadline ||
                Date.parse(lot.deadline) <= now + offset ||
                !["OPEN", "EXTENDED"].includes(lot.state)
              }
              onClick={() => setMode("bid")}
            >
              Place maximum bid
            </button>
            <h3>Recent bids</h3>
            {events.map((v) => (
              <p key={v.seq}>
                {money(v.price)} · {new Date(v.created_at).toLocaleTimeString()}
              </p>
            ))}
          </div>
        </div>
      )}
      {mode && (
        <div className="panel" role="dialog" aria-label="Auction action">
          <button className="secondary" onClick={() => setMode(null)}>
            Close
          </button>
          {mode === "login" && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                void act(async () => {
                  await api("/auth/login", {
                    Email: f.get("email"),
                    Password: f.get("password"),
                  });
                  await identify();
                });
              }}
            >
              <h2>Sign in</h2>
              <label>
                Email
                <input name="email" type="email" required />
              </label>
              <label>
                Password
                <input name="password" type="password" required />
              </label>
              <Button>Sign in</Button>
              <button
                type="button"
                className="secondary"
                onClick={() => setMode("register")}
              >
                Create account
              </button>
            </form>
          )}
          {mode === "register" && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                void act(async () => {
                  await api("/auth/register", {
                    Email: f.get("email"),
                    Password: f.get("password"),
                  });
                  setErr(
                    "Account created. Verify your email before signing in.",
                  );
                  setMode("login");
                });
              }}
            >
              <h2>Create account</h2>
              <label>
                Email
                <input name="email" type="email" required />
              </label>
              <label>
                Password
                <input
                  name="password"
                  type="password"
                  minLength={12}
                  maxLength={72}
                  required
                />
              </label>
              <Button>Create account</Button>
            </form>
          )}
          {mode === "sale" && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                void act(async () => {
                  await api("/estates/" + estateId + "/register", {
                    Accepted: f.has("accepted"),
                  });
                  await identify();
                });
              }}
            >
              <h2>Register for sale</h2>
              <p>{data?.estate.terms || "No additional sale terms."}</p>
              {data?.estate.terms && (
                <label>
                  <input type="checkbox" name="accepted" required /> Accept sale
                  terms
                </label>
              )}
              <Button>Register</Button>
            </form>
          )}
          {mode === "bid" && lot && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                void act(() =>
                  api("/lots/" + lot.id + "/bid", {
                    Maximum: Math.round(Number(f.get("maximum")) * 100),
                    Key: crypto.randomUUID(),
                  }),
                );
              }}
            >
              <h2>Confirm maximum bid</h2>
              <label>
                Maximum in USD
                <input
                  name="maximum"
                  type="number"
                  min={minimum / 100}
                  step="0.01"
                  required
                />
              </label>
              <p>Your maximum is private. Bids are binding.</p>
              <Button>Confirm bid</Button>
            </form>
          )}
        </div>
      )}
    </main>
  );
}
