import { useState, useCallback, useEffect, useRef, useMemo, forwardRef } from 'react'
import {
  Upload,
  FolderPlus,
  ChevronDown,
  Menu,
  RefreshCw,
  Eye,
  EyeOff,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import { useSidebarStore } from '@/stores/sidebar-store'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/patterns/PageHeader'
import { PageTabs } from '@/components/patterns/PageTabs'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useT } from '@/i18n'
import { listFiles, mkdir, rename, deleteFiles, compress, decompress } from '@/api/files'
import { createTempAccess, getDownloadUrl } from '@/api/files'
import type { FileItem, TeamProjectItem, MyProjectItem } from '@/api/types'
import { useFileUpload } from '@/hooks/useFileUpload'
import { evictCachedBlob } from '@/lib/file-blob-cache'
import { FileList, type FileListApi } from './FileList'
import { TeamProjectView, type TeamProjectViewHandle } from './TeamProjectView'
import { TeamProjectFiles, type TeamProjectFilesHandle } from './TeamProjectFiles'
import { MyProjectView, type MyProjectViewHandle } from './MyProjectView'
import { MyProjectFiles, type MyProjectFilesHandle } from './MyProjectFiles'

/** 隐藏文件显隐开关的本地持久化键（用户级偏好） */
const SHOW_HIDDEN_STORAGE_KEY = 'goraven.filesShowHidden'

export function Component() {
  const [tab, setTab] = useState<'files' | 'projects' | 'team'>('files')
  const [activeTeamProject, setActiveTeamProject] = useState<TeamProjectItem | null>(null)
  const [activeMyProject, setActiveMyProject] = useState<MyProjectItem | null>(null)
  const [plusOpen, setPlusOpen] = useState(false)
  const [showHidden, setShowHidden] = useState(() => localStorage.getItem(SHOW_HIDDEN_STORAGE_KEY) === '1')
  const plusRef = useRef<HTMLDivElement>(null)
  const mineRef = useRef<MineFilesHandle>(null)
  const myViewRef = useRef<MyProjectViewHandle>(null)
  const myFilesRef = useRef<MyProjectFilesHandle>(null)
  const teamFilesRef = useRef<TeamProjectFilesHandle>(null)
  const teamViewRef = useRef<TeamProjectViewHandle>(null)
  const t = useT()
  const openMobile = useSidebarStore((s) => s.openMobile)

  const switchTab = useCallback((newTab: 'files' | 'projects' | 'team') => {
    setTab(newTab)
    setPlusOpen(false)
    if (newTab !== 'team') setActiveTeamProject(null)
    if (newTab !== 'projects') setActiveMyProject(null)
  }, [])

  const toggleShowHidden = useCallback(() => {
    setShowHidden((prev) => {
      const next = !prev
      localStorage.setItem(SHOW_HIDDEN_STORAGE_KEY, next ? '1' : '0')
      return next
    })
  }, [])

  // 仅在查看文件列表时显示隐藏文件开关
  const showHiddenToggle = tab === 'files' || (tab === 'projects' && !!activeMyProject) || (tab === 'team' && !!activeTeamProject)

  useEffect(() => {
    if (!plusOpen) return
    const handler = (e: MouseEvent) => {
      if (plusRef.current && !plusRef.current.contains(e.target as Node)) setPlusOpen(false)
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [plusOpen])

  return (
    <div className="flex h-full flex-col bg-bg-base">
      <PageHeader
        title={t('sidebar.workspace')}
        actions={
          <>
            <Button
              variant="ghost"
              size="icon"
              onClick={openMobile}
              aria-label={t('sidebar.menu')}
              className="md:hidden"
            >
              <Menu className="size-4" />
            </Button>

            {showHiddenToggle && (
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={toggleShowHidden}
                    aria-label={showHidden ? t('files.hideHidden') : t('files.showHidden')}
                    aria-pressed={showHidden}
                    className={cn(showHidden && 'bg-accent-soft text-accent hover:bg-accent-soft hover:text-accent')}
                  >
                    {showHidden ? <Eye className="size-4" /> : <EyeOff className="size-4" />}
                  </Button>
                </TooltipTrigger>
                <TooltipContent>{showHidden ? t('files.hideHidden') : t('files.showHidden')}</TooltipContent>
              </Tooltip>
            )}

            {tab === 'files' && (
              <div className="relative" ref={plusRef}>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setPlusOpen((v) => !v)}
                  title={t('files.new')}
                  aria-expanded={plusOpen}
                  className="h-8 gap-1 bg-transparent px-1.5 text-[13px] font-medium text-accent hover:bg-transparent hover:text-accent-hover hover:underline hover:underline-offset-4"
                >
                  {t('files.new')}
                  <ChevronDown className={cn('size-3 transition-transform', plusOpen && 'rotate-180')} />
                </Button>
                {plusOpen && (
                  <div className="absolute right-0 top-full z-50 mt-1 min-w-[140px] rounded-md border border-border bg-bg-layer-2 py-1 shadow-pop">
                    <button
                      onClick={() => { setPlusOpen(false); mineRef.current?.upload() }}
                      className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm text-text-2 transition-colors hover:bg-bg-hover hover:text-text-1"
                    >
                      <Upload className="size-3.5 text-cat-1" />
                      {t('files.upload')}
                    </button>
                    <button
                      onClick={() => { setPlusOpen(false); mineRef.current?.newFolder() }}
                      className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm text-text-2 transition-colors hover:bg-bg-hover hover:text-text-1"
                    >
                      <FolderPlus className="size-3.5 text-folder" />
                      {t('files.newFolderTitle')}
                    </button>
                  </div>
                )}
              </div>
            )}

            {tab === 'projects' && !activeMyProject && (
              <div className="relative flex items-center gap-0.5" ref={plusRef}>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => myViewRef.current?.syncProjects()}
                    >
                      <RefreshCw className="size-4" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{t('files.refreshMyProjectsTip')}</TooltipContent>
                </Tooltip>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => myViewRef.current?.createProject()}
                  title={t('files.newProject')}
                  className="h-8 bg-transparent px-1.5 text-[13px] font-medium text-accent hover:bg-transparent hover:text-accent-hover hover:underline hover:underline-offset-4"
                >
                  {t('files.new')}
                </Button>
              </div>
            )}

            {tab === 'projects' && activeMyProject && (
              <div className="relative" ref={plusRef}>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setPlusOpen((v) => !v)}
                  title={t('files.new')}
                  aria-expanded={plusOpen}
                  className="h-8 gap-1 bg-transparent px-1.5 text-[13px] font-medium text-accent hover:bg-transparent hover:text-accent-hover hover:underline hover:underline-offset-4"
                >
                  {t('files.new')}
                  <ChevronDown className={cn('size-3 transition-transform', plusOpen && 'rotate-180')} />
                </Button>
                {plusOpen && (
                  <div className="absolute right-0 top-full z-50 mt-1 min-w-[140px] rounded-md border border-border bg-bg-layer-2 py-1 shadow-pop">
                    <button
                      onClick={() => { setPlusOpen(false); myFilesRef.current?.upload() }}
                      className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm text-text-2 transition-colors hover:bg-bg-hover hover:text-text-1"
                    >
                      <Upload className="size-3.5 text-cat-1" />
                      {t('files.upload')}
                    </button>
                    <button
                      onClick={() => { setPlusOpen(false); myFilesRef.current?.newFolder() }}
                      className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm text-text-2 transition-colors hover:bg-bg-hover hover:text-text-1"
                    >
                      <FolderPlus className="size-3.5 text-folder" />
                      {t('files.newFolderTitle')}
                    </button>
                  </div>
                )}
              </div>
            )}

            {tab === 'team' && !activeTeamProject && (
              <div className="relative" ref={plusRef}>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => teamViewRef.current?.createProject()}
                  title={t('files.newTeamProject')}
                  className="h-8 bg-transparent px-1.5 text-[13px] font-medium text-accent hover:bg-transparent hover:text-accent-hover hover:underline hover:underline-offset-4"
                >
                  {t('files.new')}
                </Button>
              </div>
            )}

            {tab === 'team' && activeTeamProject && (
              <div className="relative" ref={plusRef}>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setPlusOpen((v) => !v)}
                  title={t('files.new')}
                  aria-expanded={plusOpen}
                  className="h-8 gap-1 bg-transparent px-1.5 text-[13px] font-medium text-accent hover:bg-transparent hover:text-accent-hover hover:underline hover:underline-offset-4"
                >
                  {t('files.new')}
                  <ChevronDown className={cn('size-3 transition-transform', plusOpen && 'rotate-180')} />
                </Button>
                {plusOpen && (
                  <div className="absolute right-0 top-full z-50 mt-1 min-w-[140px] rounded-md border border-border bg-bg-layer-2 py-1 shadow-pop">
                    <button
                      onClick={() => { setPlusOpen(false); teamFilesRef.current?.upload() }}
                      className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm text-text-2 transition-colors hover:bg-bg-hover hover:text-text-1"
                    >
                      <Upload className="size-3.5 text-cat-1" />
                      {t('files.upload')}
                    </button>
                    <button
                      onClick={() => { setPlusOpen(false); teamFilesRef.current?.newFolder() }}
                      className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm text-text-2 transition-colors hover:bg-bg-hover hover:text-text-1"
                    >
                      <FolderPlus className="size-3.5 text-folder" />
                      {t('files.newFolderTitle')}
                    </button>
                  </div>
                )}
              </div>
            )}
          </>
        }
      />

      <PageTabs
        value={tab}
        onChange={switchTab}
        items={[
          { value: 'files', label: t('files.myFiles') },
          { value: 'projects', label: t('files.myProjects') },
          { value: 'team', label: t('files.teamProjects') },
        ]}
        className="px-6"
      />

      {/* Content area */}
      <div className="flex-1 min-h-0">
        {tab === 'files' && (
          <MineFiles ref={mineRef} showHidden={showHidden} />
        )}
        {tab === 'projects' && !activeMyProject && (
          <MyProjectView
            ref={myViewRef}
            onEnterProject={setActiveMyProject}
          />
        )}
        {tab === 'projects' && activeMyProject && (
          <MyProjectFiles
            ref={myFilesRef}
            key={activeMyProject.id}
            project={activeMyProject}
            showHidden={showHidden}
            onBack={() => setActiveMyProject(null)}
          />
        )}
        {tab === 'team' && !activeTeamProject && (
          <TeamProjectView
            ref={teamViewRef}
            onEnterProject={setActiveTeamProject}
          />
        )}
        {tab === 'team' && activeTeamProject && (
          <TeamProjectFiles
            ref={teamFilesRef}
            key={activeTeamProject.id}
            project={activeTeamProject}
            showHidden={showHidden}
            onBack={() => setActiveTeamProject(null)}
          />
        )}
      </div>
    </div>
  )
}

interface MineFilesHandle {
  upload: () => void
  newFolder: () => void
  refresh: () => void
}

const MineFiles = forwardRef<MineFilesHandle, { showHidden: boolean }>(function MineFiles({ showHidden }, ref) {
  const t = useT()
  const { upload, progress: uploadProgress, isUploading } = useFileUpload()

  const api = useMemo<FileListApi>(() => ({
    list: (dir, showHidden) => listFiles(dir, undefined, undefined, showHidden),
    mkdir: (dir) => mkdir(dir),
    rename: (oldPath, newPath) => rename(oldPath, newPath),
    remove: (paths) => deleteFiles(paths),
    compress: (req) => compress(req),
    decompress: (req) => decompress(req),
    downloadUrl: (path) => getDownloadUrl(path),
    createAccess: (path, type) => createTempAccess(path, type),
  }), [])

  const uploadFile = useCallback((file: File, dir: string) => upload(file, dir), [upload])
  const evictCache = useCallback((path: string) => evictCachedBlob(getDownloadUrl(path)), [])
  const isProtected = useCallback((item: FileItem) => !!item.isDefault, [])
  const filterAtRoot = useCallback((item: FileItem) => !(item.isDir && item.name === 'projects'), [])

  return (
    <FileList
      ref={ref}
      initialDir="/"
      api={api}
      uploadFile={uploadFile}
      uploadProgress={uploadProgress}
      isUploading={isUploading}
      evictCache={evictCache}
      isProtected={isProtected}
      filterAtRoot={filterAtRoot}
      showHidden={showHidden}
      errorHint={t('files.errReadDir')}
    />
  )
})