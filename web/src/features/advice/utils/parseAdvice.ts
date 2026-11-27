export type ParsedAdvice = {
  headline: string | null;
  points: string[];
};

export function parseAdviceBody(body: string): ParsedAdvice {
  const lines = body
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);

  if (!lines.length) {
    return { headline: null, points: [] };
  }

  const points: string[] = [];
  let headline: string | null = null;

  for (const line of lines) {
    const bullet = line.match(/^[-*•]\s+(.+)$/) || line.match(/^\d+[.)]\s+(.+)$/);
    if (bullet) {
      points.push(bullet[1].trim());
      continue;
    }
    if (!headline && points.length === 0) {
      headline = line;
      continue;
    }
    points.push(line);
  }

  if (!points.length && headline) {
    return { headline: null, points: [headline] };
  }

  return { headline, points };
}
