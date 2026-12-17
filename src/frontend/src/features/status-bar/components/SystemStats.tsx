import { useEffect, useState } from 'react'
import { Cpu, MemoryStick, HardDrive } from 'lucide-react'

interface SystemStatsPayload {
	cpuPercent: number
	memory: { usedBytes: number; totalBytes: number; percent: number }
	disk: { usedBytes: number; totalBytes: number; percent: number }
	available: boolean
}

function formatBytes(bytes: number): string {
	if (!bytes || bytes <= 0) return '0 GB'
	const gb = bytes / (1024 * 1024 * 1024)
	if (gb >= 10) return `${gb.toFixed(0)} GB`
	return `${gb.toFixed(1)} GB`
}

export function SystemStats() {
	const [stats, setStats] = useState<SystemStatsPayload | null>(null)

	useEffect(() => {
		let cancelled = false
		const load = async () => {
			try {
				const res = await fetch('/api/system/stats', { cache: 'no-store' })
				if (!res.ok) return
				const json = await res.json()
				if (!cancelled) setStats(json?.data ?? null)
			} catch {
				// Keep the last good values; the next poll retries.
			}
		}
		load()
		const timer = setInterval(load, 2000)
		return () => {
			cancelled = true
			clearInterval(timer)
		}
	}, [])

	if (!stats?.available) return null

	return (
		<div
			data-testid="status-bar-system-stats"
			className="absolute left-1/2 top-1/2 hidden -translate-x-1/2 -translate-y-1/2 items-center gap-2.5 whitespace-nowrap text-[11px] font-sans text-muted-foreground select-none md:flex"
		>
			<span
				className="flex items-center gap-1"
				title={`CPU usage: ${stats.cpuPercent.toFixed(1)}%`}
			>
				<Cpu className="h-3 w-3 shrink-0" />
				<span>CPU {Math.round(stats.cpuPercent)}%</span>
			</span>
			{stats.memory.totalBytes > 0 && (
				<>
					<span className="h-3 w-px bg-border shrink-0" />
					<span
						className="flex items-center gap-1"
						title={`Memory: ${formatBytes(stats.memory.usedBytes)} / ${formatBytes(stats.memory.totalBytes)}`}
					>
						<MemoryStick className="h-3 w-3 shrink-0" />
						<span>MEM {Math.round(stats.memory.percent)}%</span>
					</span>
				</>
			)}
			{stats.disk.totalBytes > 0 && (
				<>
					<span className="h-3 w-px bg-border shrink-0" />
					<span
						className="flex items-center gap-1"
						title={`Disk: ${formatBytes(stats.disk.usedBytes)} / ${formatBytes(stats.disk.totalBytes)}`}
					>
						<HardDrive className="h-3 w-3 shrink-0" />
						<span>DISK {Math.round(stats.disk.percent)}%</span>
					</span>
				</>
			)}
		</div>
	)
}
