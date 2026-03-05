import { useEffect, useRef, useState } from "react";
import { GetWaveform } from "../../wailsjs/go/main/App";
import { waveform } from "../../wailsjs/go/models";

interface WaveformDisplayProps {
  audioHash: string;
  color?: string;
  version?: number;
}

function toUint8Array(data: unknown): Uint8Array {
  // Go's encoding/json encodes []byte as base64 string
  if (typeof data === "string") {
    const binary = atob(data);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
      bytes[i] = binary.charCodeAt(i);
    }
    return bytes;
  }
  // If it's already a number array
  if (Array.isArray(data)) {
    return new Uint8Array(data);
  }
  return new Uint8Array(0);
}

function decodeWaveformPairs(
  raw: unknown
): { min: number; max: number }[] {
  const bytes = toUint8Array(raw);
  if (bytes.length < 4) return [];
  const view = new DataView(bytes.buffer);
  const pairs: { min: number; max: number }[] = [];
  for (let i = 0; i + 3 < bytes.length; i += 4) {
    const min = view.getInt16(i, true);
    const max = view.getInt16(i + 2, true);
    pairs.push({ min, max });
  }
  return pairs;
}

export function WaveformDisplay({ audioHash, color, version }: WaveformDisplayProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const [rawData, setRawData] = useState<any>(null);

  // Fetch waveform data
  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(false);
    setRawData(null);

    GetWaveform(audioHash)
      .then((resp: waveform.WaveformResponse) => {
        if (cancelled) return;
        if (!resp || !resp.overviewData) {
          setLoading(false);
          setError(true);
          return;
        }
        console.log("Waveform data type:", typeof resp.overviewData, "sample:", JSON.stringify(resp.overviewData).substring(0, 100));
        setRawData(resp.overviewData);
        setLoading(false);
      })
      .catch((e) => {
        if (!cancelled) {
          console.error("GetWaveform error:", e);
          setLoading(false);
          setError(true);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [audioHash, version]);

  // Draw on canvas after data is loaded and canvas is mounted
  useEffect(() => {
    if (!rawData) return;
    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const pairs = decodeWaveformPairs(rawData);
    console.log("Waveform pairs:", pairs.length, "first:", pairs[0]);
    if (pairs.length === 0) return;

    const width = canvas.width;
    const height = canvas.height;
    const midY = height / 2;

    ctx.clearRect(0, 0, width, height);

    const fillColor = color || "#3b82f6";
    ctx.fillStyle = fillColor;

    const barWidth = width / pairs.length;

    for (let i = 0; i < pairs.length; i++) {
      const { min, max } = pairs[i];
      const minNorm = (min / 32768) * midY;
      const maxNorm = (max / 32768) * midY;

      const x = i * barWidth;
      const y = midY - maxNorm;
      const h = maxNorm - minNorm;

      ctx.fillRect(x, y, Math.max(barWidth - 0.5, 0.5), Math.max(h, 1));
    }
  }, [rawData, color]);

  if (loading) {
    return (
      <div className="h-20 bg-muted/30 rounded flex items-center justify-center">
        <span className="text-xs text-muted-foreground">Loading waveform...</span>
      </div>
    );
  }

  if (error) {
    return (
      <div className="h-20 bg-muted/30 rounded flex items-center justify-center">
        <span className="text-xs text-muted-foreground">No waveform data</span>
      </div>
    );
  }

  return (
    <canvas
      ref={canvasRef}
      width={640}
      height={80}
      className="w-full h-20 rounded bg-muted/30"
    />
  );
}
