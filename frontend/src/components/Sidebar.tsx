import { Button } from "@/components/ui/button";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";
import { FilterPanel } from "./FilterPanel";
import { FolderPlus, Scan, Trash2 } from "lucide-react";
import { librarypath } from "../../wailsjs/go/models";

interface SidebarProps {
  libraryPaths: librarypath.LibraryPath[];
  onAddPath: () => void;
  onRemovePath: (id: number) => void;
  onScan: () => void;
  scanning: boolean;
  scanProgress: { current: number; total: number } | null;
  // Filters
  bpmRange: [number, number];
  onBpmChange: (range: [number, number]) => void;
  filterKeys: string[];
  availableKeys: string[];
  onKeysChange: (keys: string[]) => void;
  filterGenres: string[];
  availableGenres: string[];
  onGenresChange: (genres: string[]) => void;
  minRating: number;
  onMinRatingChange: (rating: number) => void;
}

export function Sidebar({
  libraryPaths,
  onAddPath,
  onRemovePath,
  onScan,
  scanning,
  scanProgress,
  bpmRange,
  onBpmChange,
  filterKeys,
  availableKeys,
  onKeysChange,
  filterGenres,
  availableGenres,
  onGenresChange,
  minRating,
  onMinRatingChange,
}: SidebarProps) {
  return (
    <div className="flex flex-col h-full border-r border-border bg-card">
      <div className="p-3">
        <h2 className="text-sm font-semibold mb-2">Library</h2>
        <div className="flex gap-1.5 mb-2">
          <Button onClick={onAddPath} size="sm" variant="outline" className="flex-1 h-7 text-xs">
            <FolderPlus className="w-3.5 h-3.5 mr-1" /> Add
          </Button>
          <Button
            onClick={onScan}
            disabled={scanning || libraryPaths.length === 0}
            size="sm"
            variant="outline"
            className="h-7 text-xs"
          >
            <Scan className={`w-3.5 h-3.5 mr-1 ${scanning ? "animate-spin" : ""}`} />
            {scanning ? "..." : "Scan"}
          </Button>
        </div>
        {scanProgress && (
          <div className="text-xs text-muted-foreground mb-2">
            Scanning {scanProgress.current}/{scanProgress.total}
          </div>
        )}
      </div>

      <ScrollArea className="flex-1 px-3">
        <div className="space-y-1 mb-3">
          {libraryPaths.map((lp) => (
            <div
              key={lp.ID}
              className="flex items-center justify-between gap-1 text-xs group"
            >
              <span className="truncate text-muted-foreground" title={lp.Path}>
                {lp.Path.split("/").pop()}
              </span>
              <button
                onClick={() => onRemovePath(lp.ID)}
                className="opacity-0 group-hover:opacity-100 text-destructive hover:text-destructive/80 p-0.5"
              >
                <Trash2 className="w-3 h-3" />
              </button>
            </div>
          ))}
          {libraryPaths.length === 0 && (
            <p className="text-xs text-muted-foreground">No library paths</p>
          )}
        </div>

        <FilterPanel
          bpmRange={bpmRange}
          onBpmChange={onBpmChange}
          keys={filterKeys}
          availableKeys={availableKeys}
          onKeysChange={onKeysChange}
          genres={filterGenres}
          availableGenres={availableGenres}
          onGenresChange={onGenresChange}
          minRating={minRating}
          onMinRatingChange={onMinRatingChange}
        />
      </ScrollArea>
    </div>
  );
}
