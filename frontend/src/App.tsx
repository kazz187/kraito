import { useState, useEffect } from "react";
import "@/index.css";
import {
  AddLibraryPath,
  GetLibraryPaths,
  RemoveLibraryPath,
  SelectDirectory,
  ScanLibrary,
  GetTracks,
  SearchTracks,
} from "../wailsjs/go/main/App";
import { librarypath, track } from "../wailsjs/go/models";
import { EventsOn } from "../wailsjs/runtime/runtime";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

interface ScanProgress {
  total: number;
  current: number;
  filePath: string;
  error?: string;
}

function App() {
  const [libraryPaths, setLibraryPaths] = useState<librarypath.LibraryPath[]>([]);
  const [tracks, setTracks] = useState<track.TrackWithFile[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const [scanning, setScanning] = useState(false);
  const [scanProgress, setScanProgress] = useState<ScanProgress | null>(null);

  useEffect(() => {
    loadLibraryPaths();
    loadTracks();

    const unsubProgress = EventsOn("scan:progress", (progress: ScanProgress) => {
      setScanProgress(progress);
    });
    const unsubComplete = EventsOn("scan:complete", () => {
      setScanning(false);
      setScanProgress(null);
      loadTracks();
    });
    const unsubError = EventsOn("scan:error", (err: string) => {
      setScanning(false);
      setScanProgress(null);
      console.error("Scan error:", err);
    });

    return () => {
      unsubProgress();
      unsubComplete();
      unsubError();
    };
  }, []);

  async function loadLibraryPaths() {
    try {
      const paths = await GetLibraryPaths();
      setLibraryPaths(paths || []);
    } catch (e) {
      console.error(e);
    }
  }

  async function loadTracks() {
    try {
      const result = await GetTracks(0, 200);
      setTracks(result || []);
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

  async function handleSearch() {
    try {
      if (searchQuery.trim()) {
        const result = await SearchTracks(searchQuery, 0, 200);
        setTracks(result || []);
      } else {
        await loadTracks();
      }
    } catch (e) {
      console.error(e);
    }
  }

  return (
    <div className="min-h-screen bg-slate-900 text-slate-100 p-6">
      <h1 className="text-3xl font-bold mb-6">Kraito</h1>

      <div className="grid grid-cols-3 gap-6">
        {/* Library Paths */}
        <Card className="bg-slate-800 border-slate-700">
          <CardHeader>
            <CardTitle className="text-slate-100">Library Paths</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {libraryPaths.map((lp) => (
              <div key={lp.ID} className="flex items-center justify-between gap-2 text-sm">
                <span className="truncate text-slate-300">{lp.Path}</span>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => handleRemovePath(lp.ID)}
                  className="text-red-400 hover:text-red-300 shrink-0"
                >
                  Remove
                </Button>
              </div>
            ))}
            <div className="flex gap-2 pt-2">
              <Button onClick={handleAddPath} className="flex-1" size="sm">
                Add Folder
              </Button>
              <Button
                onClick={handleScan}
                disabled={scanning || libraryPaths.length === 0}
                variant="secondary"
                size="sm"
              >
                {scanning ? "Scanning..." : "Scan"}
              </Button>
            </div>
            {scanProgress && (
              <div className="text-xs text-slate-400 pt-1">
                {scanProgress.current}/{scanProgress.total}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Track List */}
        <div className="col-span-2 space-y-4">
          <div className="flex gap-2">
            <Input
              placeholder="Search tracks..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && handleSearch()}
              className="bg-slate-800 border-slate-700 text-slate-100"
            />
            <Button onClick={handleSearch} variant="secondary">
              Search
            </Button>
          </div>

          <Card className="bg-slate-800 border-slate-700">
            <CardContent className="p-0">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-slate-700 text-slate-400">
                    <th className="text-left p-3">Title</th>
                    <th className="text-left p-3">Artist</th>
                    <th className="text-left p-3">Album</th>
                    <th className="text-right p-3">BPM</th>
                    <th className="text-left p-3">Key</th>
                  </tr>
                </thead>
                <tbody>
                  {tracks.map((t, i) => (
                    <tr
                      key={t.audioHash + i}
                      className="border-b border-slate-700/50 hover:bg-slate-700/30"
                    >
                      <td className="p-3">{t.title || t.fileName}</td>
                      <td className="p-3 text-slate-300">{t.artist || "-"}</td>
                      <td className="p-3 text-slate-400">{t.album || "-"}</td>
                      <td className="p-3 text-right text-slate-300">
                        {t.bpm ? t.bpm.toFixed(1) : "-"}
                      </td>
                      <td className="p-3 text-slate-300">{t.key || "-"}</td>
                    </tr>
                  ))}
                  {tracks.length === 0 && (
                    <tr>
                      <td colSpan={5} className="p-8 text-center text-slate-500">
                        No tracks. Add a library path and scan.
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}

export default App;
