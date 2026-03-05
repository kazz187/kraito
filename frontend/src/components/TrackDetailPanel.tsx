import { Separator } from "@/components/ui/separator";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Slider } from "@/components/ui/slider";
import { WaveformDisplay } from "./WaveformDisplay";
import { RatingStars } from "./RatingStars";
import { ColorPicker } from "./ColorPicker";
import { formatDuration } from "@/lib/format";
import { track } from "../../wailsjs/go/models";
import { UpdateTrack } from "../../wailsjs/go/main/App";
import { X } from "lucide-react";

interface TrackDetailPanelProps {
  track: track.TrackWithFile;
  onClose: () => void;
  onTrackUpdated: () => void;
  waveformVersion?: number;
}

export function TrackDetailPanel({
  track: t,
  onClose,
  onTrackUpdated,
  waveformVersion,
}: TrackDetailPanelProps) {
  async function handleUpdate(updates: {
    rating?: number;
    color?: string;
    energy?: number;
  }) {
    try {
      await UpdateTrack({
        audioHash: t.audioHash,
        rating: updates.rating ?? t.rating,
        color: updates.color ?? t.color,
        energy: updates.energy ?? t.energy,
      });
      onTrackUpdated();
    } catch (e) {
      console.error("Update track failed:", e);
    }
  }

  return (
    <div className="flex flex-col h-full border-l border-border bg-card">
      <div className="flex items-center justify-between p-3 border-b border-border">
        <h3 className="text-sm font-semibold truncate">
          {t.title || t.fileName}
        </h3>
        <button onClick={onClose} className="text-muted-foreground hover:text-foreground p-0.5">
          <X className="w-4 h-4" />
        </button>
      </div>

      <ScrollArea className="flex-1 p-3">
        <div className="space-y-4">
          <WaveformDisplay audioHash={t.audioHash} color={t.color} version={waveformVersion} />

          <div>
            <h4 className="text-xs font-medium text-muted-foreground mb-1.5">Rating</h4>
            <RatingStars
              value={t.rating}
              onChange={(rating) => handleUpdate({ rating })}
            />
          </div>

          <div>
            <h4 className="text-xs font-medium text-muted-foreground mb-1.5">Color</h4>
            <ColorPicker
              value={t.color}
              onChange={(color) => handleUpdate({ color })}
            />
          </div>

          <div>
            <h4 className="text-xs font-medium text-muted-foreground mb-1.5">
              Energy: {t.energy || 0}
            </h4>
            <Slider
              min={0}
              max={10}
              step={1}
              value={[t.energy || 0]}
              onValueChange={([energy]) => handleUpdate({ energy })}
            />
          </div>

          <Separator />

          <div className="space-y-2 text-xs">
            <DetailRow label="Artist" value={t.artist} />
            <DetailRow label="Album" value={t.album} />
            <DetailRow label="Album Artist" value={t.albumArtist} />
            <DetailRow label="Genre" value={t.genre} />
            <DetailRow label="Key" value={t.key} />
            <DetailRow label="BPM" value={t.bpm?.toFixed(1)} />
            <DetailRow label="Duration" value={formatDuration(t.durationMs)} />
            <DetailRow label="Year" value={t.year?.toString()} />
            <DetailRow label="Track #" value={t.trackNumber?.toString()} />
            <DetailRow label="Bitrate" value={t.bitrate ? `${t.bitrate} kbps` : undefined} />
            <DetailRow label="Sample Rate" value={t.sampleRate ? `${t.sampleRate} Hz` : undefined} />
            <DetailRow label="Label" value={t.label} />
            <DetailRow label="Remixer" value={t.remixer} />
            <DetailRow label="Comment" value={t.comment} />

            <Separator />

            <DetailRow label="File" value={t.fileName} />
            <DetailRow label="Path" value={t.filePath} />
            <DetailRow label="Size" value={formatFileSize(t.fileSize)} />
          </div>
        </div>
      </ScrollArea>
    </div>
  );
}

function DetailRow({ label, value }: { label: string; value?: string | null }) {
  return (
    <div className="flex gap-2">
      <span className="text-muted-foreground shrink-0 w-20">{label}</span>
      <span className="truncate" title={value || undefined}>
        {value || "-"}
      </span>
    </div>
  );
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
