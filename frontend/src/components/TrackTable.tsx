import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
import { ScrollArea } from "@/components/ui/scroll-area";
import { formatDuration } from "@/lib/format";
import { track } from "../../wailsjs/go/models";
import { StartFileDrag } from "../../wailsjs/go/main/App";
import { ArrowDown, ArrowUp, RefreshCw } from "lucide-react";

interface TrackTableProps {
  tracks: track.TrackWithFile[];
  selectedAudioHash: string | null;
  onSelect: (track: track.TrackWithFile) => void;
  onRescanTrack: (track: track.TrackWithFile) => void;
  sortField: string;
  sortAsc: boolean;
  onSort: (field: string) => void;
}

const COLUMNS = [
  { key: "title", label: "Title", align: "left" as const },
  { key: "artist", label: "Artist", align: "left" as const },
  { key: "album", label: "Album", align: "left" as const },
  { key: "bpm", label: "BPM", align: "right" as const },
  { key: "key", label: "Key", align: "left" as const },
  { key: "genre", label: "Genre", align: "left" as const },
  { key: "duration", label: "Duration", align: "right" as const },
  { key: "rating", label: "Rating", align: "center" as const },
  { key: "energy", label: "Energy", align: "center" as const },
];

function handleDragStart(e: React.DragEvent, t: track.TrackWithFile) {
  e.preventDefault();
  StartFileDrag(t.filePath);
}

export function TrackTable({
  tracks,
  selectedAudioHash,
  onSelect,
  onRescanTrack,
  sortField,
  sortAsc,
  onSort,
}: TrackTableProps) {
  return (
    <ScrollArea className="flex-1">
      <Table>
        <TableHeader className="sticky top-0 bg-card z-10">
          <TableRow>
            {COLUMNS.map((col) => (
              <TableHead
                key={col.key}
                className={`cursor-pointer select-none hover:bg-accent/50 text-xs ${
                  col.align === "right"
                    ? "text-right"
                    : col.align === "center"
                    ? "text-center"
                    : "text-left"
                }`}
                onClick={() => onSort(col.key)}
              >
                <span className="inline-flex items-center gap-1">
                  {col.label}
                  {sortField === col.key &&
                    (sortAsc ? (
                      <ArrowUp className="w-3 h-3" />
                    ) : (
                      <ArrowDown className="w-3 h-3" />
                    ))}
                </span>
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {tracks.map((t) => (
            <ContextMenu key={t.audioHash + t.fileId}>
              <ContextMenuTrigger asChild>
                <TableRow
                  draggable
                  className={`cursor-pointer text-xs select-none ${
                    selectedAudioHash === t.audioHash
                      ? "bg-accent"
                      : "hover:bg-accent/50"
                  }`}
                  onClick={() => onSelect(t)}
                  onDragStart={(e) => handleDragStart(e, t)}
                >
                  <TableCell className="max-w-[200px] truncate">
                    {t.color && (
                      <span
                        className="inline-block w-2 h-2 rounded-full mr-1.5"
                        style={{ backgroundColor: t.color }}
                      />
                    )}
                    {t.title || t.fileName}
                  </TableCell>
                  <TableCell className="text-muted-foreground max-w-[150px] truncate">
                    {t.artist || "-"}
                  </TableCell>
                  <TableCell className="text-muted-foreground max-w-[150px] truncate">
                    {t.album || "-"}
                  </TableCell>
                  <TableCell className="text-right tabular-nums">
                    {t.bpm ? t.bpm.toFixed(1) : "-"}
                  </TableCell>
                  <TableCell>{t.key || "-"}</TableCell>
                  <TableCell className="text-muted-foreground max-w-[100px] truncate">
                    {t.genre || "-"}
                  </TableCell>
                  <TableCell className="text-right tabular-nums">
                    {formatDuration(t.durationMs)}
                  </TableCell>
                  <TableCell className="text-center">
                    {t.rating > 0 ? "★".repeat(t.rating) : "-"}
                  </TableCell>
                  <TableCell className="text-center">
                    {t.energy > 0 ? t.energy : "-"}
                  </TableCell>
                </TableRow>
              </ContextMenuTrigger>
              <ContextMenuContent>
                <ContextMenuItem onClick={() => onRescanTrack(t)}>
                  <RefreshCw className="w-4 h-4" />
                  Rescan Tags
                </ContextMenuItem>
              </ContextMenuContent>
            </ContextMenu>
          ))}
          {tracks.length === 0 && (
            <TableRow>
              <TableCell
                colSpan={COLUMNS.length}
                className="text-center py-8 text-muted-foreground"
              >
                No tracks. Add a library path and scan.
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </ScrollArea>
  );
}
