import { useState, useEffect, useCallback } from "react";
import "@/index.css";
import {
  AddLibraryPath,
  GetLibraryPaths,
  RemoveLibraryPath,
  SelectDirectory,
  ScanLibrary,
  FilterTracks,
  GetDistinctKeys,
  GetDistinctGenres,
  GenerateWaveforms,
  RescanTrack,
} from "../wailsjs/go/main/App";
import { librarypath, track } from "../wailsjs/go/models";
import { EventsOn } from "../wailsjs/runtime/runtime";
import { useDebounce } from "@/hooks/use-debounce";
import { Sidebar } from "@/components/Sidebar";
import { SearchBar } from "@/components/SearchBar";
import { TrackTable } from "@/components/TrackTable";
import { TrackDetailPanel } from "@/components/TrackDetailPanel";
import { DuplicateManager } from "@/components/DuplicateManager";
import { Button } from "@/components/ui/button";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Copy } from "lucide-react";

interface ScanProgress {
  total: number;
  current: number;
  filePath: string;
  error?: string;
}

function App() {
  const [libraryPaths, setLibraryPaths] = useState<librarypath.LibraryPath[]>([]);
  const [tracks, setTracks] = useState<track.TrackWithFile[]>([]);
  const [totalCount, setTotalCount] = useState(0);
  const [searchQuery, setSearchQuery] = useState("");
  const [scanning, setScanning] = useState(false);
  const [scanProgress, setScanProgress] = useState<ScanProgress | null>(null);
  const [selectedTrack, setSelectedTrack] = useState<track.TrackWithFile | null>(null);
  const [sortField, setSortField] = useState("artist");
  const [sortAsc, setSortAsc] = useState(true);
  const [duplicateOpen, setDuplicateOpen] = useState(false);
  const [waveformVersion, setWaveformVersion] = useState(0);

  // Filter state
  const [bpmRange, setBpmRange] = useState<[number, number]>([0, 200]);
  const [filterKeys, setFilterKeys] = useState<string[]>([]);
  const [filterGenres, setFilterGenres] = useState<string[]>([]);
  const [minRating, setMinRating] = useState(0);
  const [availableKeys, setAvailableKeys] = useState<string[]>([]);
  const [availableGenres, setAvailableGenres] = useState<string[]>([]);

  const debouncedQuery = useDebounce(searchQuery, 300);

  const loadTracks = useCallback(async () => {
    try {
      const result = await FilterTracks({
        query: debouncedQuery,
        bpmMin: bpmRange[0] > 0 ? bpmRange[0] : undefined,
        bpmMax: bpmRange[1] < 200 ? bpmRange[1] : undefined,
        keys: filterKeys,
        genres: filterGenres,
        minRating: minRating > 0 ? minRating : undefined,
        sortField,
        sortAsc,
        offset: 0,
        limit: 500,
      });
      setTracks(result?.tracks || []);
      setTotalCount(result?.totalCount || 0);
    } catch (e) {
      console.error(e);
    }
  }, [debouncedQuery, bpmRange, filterKeys, filterGenres, minRating, sortField, sortAsc]);

  useEffect(() => {
    loadLibraryPaths();
    loadFilterOptions();
    generateWaveforms();
  }, []);

  useEffect(() => {
    loadTracks();
  }, [loadTracks]);

  useEffect(() => {
    const unsubProgress = EventsOn("scan:progress", (progress: ScanProgress) => {
      setScanProgress(progress);
    });
    const unsubComplete = EventsOn("scan:complete", () => {
      setScanning(false);
      setScanProgress(null);
      loadTracks();
      loadFilterOptions();
      generateWaveforms();
    });
    const unsubError = EventsOn("scan:error", (err: string) => {
      setScanning(false);
      setScanProgress(null);
      console.error("Scan error:", err);
    });
    const unsubWaveformComplete = EventsOn("waveform:complete", () => {
      setWaveformVersion((v) => v + 1);
    });

    return () => {
      unsubProgress();
      unsubComplete();
      unsubError();
      unsubWaveformComplete();
    };
  }, [loadTracks]);

  async function loadLibraryPaths() {
    try {
      const paths = await GetLibraryPaths();
      setLibraryPaths(paths || []);
    } catch (e) {
      console.error(e);
    }
  }

  async function loadFilterOptions() {
    try {
      const [keys, genres] = await Promise.all([
        GetDistinctKeys(),
        GetDistinctGenres(),
      ]);
      setAvailableKeys(keys || []);
      setAvailableGenres(genres || []);
    } catch (e) {
      console.error(e);
    }
  }

  async function handleAddPath() {
    try {
      const dir = await SelectDirectory();
      if (!dir) return;
      await AddLibraryPath(dir);
      await loadLibraryPaths();
    } catch (e) {
      console.error(e);
    }
  }

  async function handleRemovePath(id: number) {
    try {
      await RemoveLibraryPath(id);
      await loadLibraryPaths();
    } catch (e) {
      console.error(e);
    }
  }

  async function handleScan() {
    setScanning(true);
    try {
      await ScanLibrary();
    } catch (e) {
      console.error(e);
      setScanning(false);
    }
  }

  function handleSort(field: string) {
    if (sortField === field) {
      setSortAsc(!sortAsc);
    } else {
      setSortField(field);
      setSortAsc(true);
    }
  }

  async function handleRescanTrack(t: track.TrackWithFile) {
    try {
      await RescanTrack(t.filePath);
      await loadTracks();
    } catch (e) {
      console.error("Rescan track failed:", e);
    }
  }

  async function generateWaveforms() {
    try {
      await GenerateWaveforms();
    } catch (e) {
      console.error(e);
    }
  }

  return (
    <TooltipProvider>
      <div className="h-screen flex flex-col bg-background text-foreground dark">
        <div className="flex-1 flex overflow-hidden">
          {/* Sidebar */}
          <div className="w-[240px] shrink-0">
            <Sidebar
              libraryPaths={libraryPaths}
              onAddPath={handleAddPath}
              onRemovePath={handleRemovePath}
              onScan={handleScan}
              scanning={scanning}
              scanProgress={scanProgress}
              bpmRange={bpmRange}
              onBpmChange={setBpmRange}
              filterKeys={filterKeys}
              availableKeys={availableKeys}
              onKeysChange={setFilterKeys}
              filterGenres={filterGenres}
              availableGenres={availableGenres}
              onGenresChange={setFilterGenres}
              minRating={minRating}
              onMinRatingChange={setMinRating}
            />
          </div>

          {/* Main content */}
          <div className="flex-1 flex flex-col overflow-hidden">
            <div className="flex items-center">
              <div className="flex-1">
                <SearchBar
                  value={searchQuery}
                  onChange={setSearchQuery}
                  totalCount={totalCount}
                />
              </div>
              <div className="px-2">
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 text-xs"
                  onClick={() => setDuplicateOpen(true)}
                >
                  <Copy className="w-3.5 h-3.5 mr-1" /> Duplicates
                </Button>
              </div>
            </div>
            <TrackTable
              tracks={tracks}
              selectedAudioHash={selectedTrack?.audioHash || null}
              onSelect={setSelectedTrack}
              onRescanTrack={handleRescanTrack}
              sortField={sortField}
              sortAsc={sortAsc}
              onSort={handleSort}
            />
          </div>

          {/* Detail panel */}
          {selectedTrack && (
            <div className="w-[360px] shrink-0">
              <TrackDetailPanel
                track={selectedTrack}
                onClose={() => setSelectedTrack(null)}
                onTrackUpdated={() => loadTracks()}
                waveformVersion={waveformVersion}
              />
            </div>
          )}
        </div>

        <DuplicateManager
          open={duplicateOpen}
          onOpenChange={setDuplicateOpen}
          onChanged={() => loadTracks()}
        />
      </div>
    </TooltipProvider>
  );
}

export default App;
