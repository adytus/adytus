<script lang="ts">
	let { days, onchange }: { days: number; onchange: (days: number) => void } = $props();
</script>

<label class="console-select">
	<span>Usage period</span>
	<select value={days} onchange={(e) => onchange(Number(e.currentTarget.value))}>
		<option value={7}>Last 7 days</option>
		<option value={30}>Last 30 days</option>
		<option value={90}>Last 90 days</option>
	</select>
</label>
