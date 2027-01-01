import { useEffect, useRef } from 'react';
import * as echarts from 'echarts/core';
import { BarChart } from 'echarts/charts';
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';
import type { ComposeOption } from 'echarts/core';
import type { BarSeriesOption } from 'echarts/charts';
import type { GridComponentOption, LegendComponentOption, TooltipComponentOption } from 'echarts/components';
import { useTheme } from '@/providers/ThemeProvider';

echarts.use([BarChart, GridComponent, TooltipComponent, LegendComponent, CanvasRenderer]);

export type ProjectOSEChartOption = ComposeOption<
  BarSeriesOption | GridComponentOption | TooltipComponentOption | LegendComponentOption
>;

export function EChartBox({ option, height = 260 }: { option: ProjectOSEChartOption; height?: number }) {
  const ref = useRef<HTMLDivElement>(null);
  const { resolvedTheme } = useTheme();

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    const styles = getComputedStyle(document.documentElement);
    const axisColor = styles.getPropertyValue('--chart-axis').trim() || '#5D6678';
    const gridColor = styles.getPropertyValue('--chart-grid').trim() || '#E4E7EC';
    const tooltipBg = styles.getPropertyValue('--bg-surface-elevated').trim() || '#FFFFFF';
    const tooltipFg = styles.getPropertyValue('--fg-primary').trim() || '#101828';
    const borderColor = styles.getPropertyValue('--border-default').trim() || '#E4E7EC';

    const instance = echarts.init(el, undefined, { renderer: 'canvas' });
    instance.setOption({
      backgroundColor: 'transparent',
      textStyle: { color: axisColor, fontFamily: 'Inter, system-ui, sans-serif' },
      tooltip: {
        trigger: 'axis',
        backgroundColor: tooltipBg,
        borderColor,
        textStyle: { color: tooltipFg, fontSize: 12 },
      },
      ...option,
      xAxis: option.xAxis
        ? {
            ...(option.xAxis as object),
            axisLabel: {
              ...((option.xAxis as { axisLabel?: object }).axisLabel ?? {}),
              color: axisColor,
            },
            axisLine: { lineStyle: { color: gridColor } },
          }
        : undefined,
      yAxis: option.yAxis
        ? {
            ...(option.yAxis as object),
            axisLabel: {
              ...((option.yAxis as { axisLabel?: object }).axisLabel ?? {}),
              color: axisColor,
            },
            splitLine: { lineStyle: { color: gridColor } },
          }
        : undefined,
      legend: option.legend
        ? {
            ...(option.legend as object),
            textStyle: { color: axisColor, fontSize: 11 },
          }
        : undefined,
    });

    const ro = new ResizeObserver(() => instance.resize());
    ro.observe(el);

    return () => {
      ro.disconnect();
      instance.dispose();
    };
  }, [option, resolvedTheme]);

  return <div ref={ref} style={{ width: '100%', height }} role="img" aria-label="Interactive bar chart" />;
}
