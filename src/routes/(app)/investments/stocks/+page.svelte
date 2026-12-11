<script lang="ts">
  import AssetsBalance from "$lib/components/AssetsBalance.svelte";
  import { ajax, type AssetBreakdown } from "$lib/utils";
  import { onMount } from "svelte";
  import type { CellComponent } from "tabulator-tables";

  let breakdowns: Record<string, AssetBreakdown> = {};

  // Parents are ledger files; leaves link to the stock's gain page.
  function fileOrStock(cell: CellComponent) {
    const group: string = cell.getValue();
    const children = cell.getData()._children?.length || 0;
    const name = group.split(":").pop();
    if (children > 0) {
      return `<span class="has-text-weight-bold">${name}</span> <span class="has-text-grey-light is-size-7">(${children})</span>`;
    }
    const stock = group.split(":").slice(1).join(":");
    return `<a href="/assets/gain/Assets:Stocks:${stock}">${name}</a>`;
  }

  onMount(async () => {
    ({ asset_breakdowns: breakdowns } = await ajax("/api/assets/stocks_by_file"));
  });
</script>

<section class="section pb-0">
  <div class="container is-fluid">
    <div class="columns">
      <div class="column is-12 pb-0">
        <AssetsBalance {breakdowns} accountFormatter={fileOrStock} />
      </div>
    </div>
  </div>
</section>
