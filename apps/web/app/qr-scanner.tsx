"use client";
import { useEffect, useRef, useState } from "react";
type Detector = {
  detect: (source: HTMLVideoElement) => Promise<{ rawValue: string }[]>;
};
type DetectorConstructor = new (options: { formats: string[] }) => Detector;
export default function QRScanner({
  onScan,
}: {
  onScan: (value: string) => void;
}) {
  const video = useRef<HTMLVideoElement>(null),
    callback = useRef(onScan);
  const [active, setActive] = useState(false),
    [err, setErr] = useState("");
  useEffect(() => {
    callback.current = onScan;
  }, [onScan]);
  useEffect(() => {
    if (!active) return;
    let stream: MediaStream | undefined,
      timer: ReturnType<typeof setTimeout>,
      stopped = false;
    const start = async () => {
      const Constructor = (
        window as unknown as { BarcodeDetector?: DetectorConstructor }
      ).BarcodeDetector;
      if (!Constructor || !navigator.mediaDevices) {
        setErr(
          "Camera QR scanning is unavailable in this browser. Enter the pass or lot ID below.",
        );
        setActive(false);
        return;
      }
      try {
        const detector = new Constructor({ formats: ["qr_code"] });
        stream = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: "environment" },
        });
        if (stopped) {
          stream.getTracks().forEach((t) => t.stop());
          return;
        }
        if (!video.current) return;
        video.current.srcObject = stream;
        await video.current.play();
        const scan = async () => {
          if (stopped || !video.current) return;
          try {
            const codes = await detector.detect(video.current);
            if (codes[0]) {
              callback.current(codes[0].rawValue);
              setActive(false);
              return;
            }
          } catch {}
          timer = setTimeout(() => void scan(), 300);
        };
        void scan();
      } catch {
        setErr("Camera access failed. Enter the pass or lot ID below.");
        setActive(false);
      }
    };
    void start();
    return () => {
      stopped = true;
      clearTimeout(timer);
      stream?.getTracks().forEach((t) => t.stop());
    };
  }, [active]);
  return (
    <div>
      <button
        className="secondary"
        type="button"
        onClick={() => {
          setErr("");
          setActive((v) => !v);
        }}
      >
        {active ? "Stop camera" : "Scan QR code"}
      </button>
      {active && (
        <video
          ref={video}
          muted
          playsInline
          style={{ width: "100%", maxWidth: 360 }}
        />
      )}
      {err && <p role="alert">{err}</p>}
    </div>
  );
}
