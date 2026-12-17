import { useMemo, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useSearchParams, Link } from 'react-router-dom';
import { similar, ratings, profile as profileApi, images, recordRecommendationEvent } from '@/lib/api';
import { PageHeader, Spinner, EmptyState, Button, Badge } from '@/components/UI';
import { Star, Heart, Link as LinkIcon, Trash2, Sparkles, RefreshCw, ThumbsDown } from 'lucide-react';
import { cn, imageUrl, thumbnailUrl } from '@/lib/utils';
import type { SimilarImage } from '@/types';
import { notifyFavoriteStateChanged } from '@/lib/favoriteFeedback';

function decodeIds(raw: string): number[] | null {
  try {
    const decoded = atob(raw);
    const parsed = JSON.parse(decoded);
    if (Array.isArray(parsed) && parsed.every((n) => typeof n === 'number' && n > 0)) {
      return parsed as number[];
    }
  } catch {
    return null;
  }
  return null;
}

function PreviewImage({
  sources,
  alt,
  className,
  title,
}: {
  sources: string[];
  alt: string;
  className: string;
  title?: string;
}) {
  const [sourceIndex, setSourceIndex] = useState(0);
  const src = sources[sourceIndex];

  if (!src) {
    return <div aria-label={alt} className={cn(className, 'bg-zinc-800')} title={title} />;
  }

  return (
    <img
      src={src}
      alt={alt}
      title={title}
      loading="lazy"
      className={className}
      onError={() => setSourceIndex((index) => index + 1)}
    />
  );
}

function SimilarTile({ item, setId }: { item: SimilarImage; setId?: string }) {
  const queryClient = useQueryClient();
  const [favorite, setFavorite] = useState(item.favorite);

  const eventMut = useMutation({
    mutationFn: (event: { event: 'open' | 'favorite' | 'not_interested' | 'rating'; rating?: number }) => {
      if (!setId) throw new Error('Recommendation set id is missing');
      return recordRecommendationEvent({
        set_id: setId,
        image_id: item.id,
        event: event.event,
        rating: event.rating,
      });
    },
    onError: (err) => console.error('Failed to record recommendation feedback:', err),
  });

  const { data: rating } = useQuery({
    queryKey: ['ratings', item.id],
    queryFn: () => ratings.get(item.id),
  });

  const setRatingMut = useMutation({
    mutationFn: (r: number) => ratings.set(item.id, r),
    onSuccess: (_, r) => {
      queryClient.invalidateQueries({ queryKey: ['ratings', item.id] });
      queryClient.invalidateQueries({ queryKey: ['similar'] });
      if (setId) {
        eventMut.mutate({ event: 'rating', rating: r });
        if (r <= 2) eventMut.mutate({ event: 'not_interested' });
      }
    },
  });

  const clearRatingMut = useMutation({
    mutationFn: () => ratings.clear(item.id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ratings', item.id] });
      queryClient.invalidateQueries({ queryKey: ['similar'] });
    },
  });

  const favMut = useMutation({
    mutationFn: () => images.toggleFavorite(item.id),
    onSuccess: (res) => {
      setFavorite(res.is_favorite);
      notifyFavoriteStateChanged(item.id, res.is_favorite);
      if (res.is_favorite && setId) eventMut.mutate({ event: 'favorite' });
    },
  });

  const handleRate = (n: number) => {
    if (n === (rating?.rating ?? 0)) {
      clearRatingMut.mutate();
    } else {
      setRatingMut.mutate(n);
    }
  };
  const isNotInterested = (rating?.rating ?? 0) <= 2 && (rating?.rating ?? 0) > 0;

  const body = (
    <div className="relative overflow-hidden rounded-lg border border-zinc-800 bg-zinc-900/50 group hover:border-zinc-600 transition-colors">
      <PreviewImage
        sources={[
          item.thumbnail_path,
          item.filename ? thumbnailUrl(item.filename) : '',
          item.web_path,
          item.filename ? imageUrl(item.filename) : '',
        ].filter(Boolean)}
        alt={item.filename}
        className="aspect-[3/4] w-full object-cover"
      />
      <div className="absolute top-2 right-2 text-[10px] font-mono px-1.5 py-0.5 rounded bg-black/75 text-white/90">
        {Math.round(item.similarity * 100)}%
      </div>
      {favorite && (
        <div className="absolute top-2 left-2">
          <Heart size={12} className="fill-red-500 text-red-500" />
        </div>
      )}

      {/* Always-visible reasons */}
      <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/85 to-transparent p-2">
        {item.reasons.length > 0 && (
          <div className="flex flex-wrap gap-1 mb-1">
            {item.reasons.slice(0, 3).map((r) => (
              <span
                key={r}
                className="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.5 rounded bg-white/10 text-white/80 whitespace-nowrap"
              >
                <Sparkles size={9} className="text-blue-400" />
                {r}
              </span>
            ))}
          </div>
        )}
      </div>

      {/* Hover controls */}
      <div className="absolute inset-0 opacity-0 group-hover:opacity-100 transition-opacity bg-black/40 flex flex-col items-center justify-end pb-2">
        <div className="flex items-center gap-0.5">
          {[1, 2, 3, 4, 5].map((n) => (
            <button
              key={n}
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                handleRate(n);
              }}
              disabled={setRatingMut.isPending || clearRatingMut.isPending}
              className="p-0.5 transition-transform hover:scale-110 disabled:opacity-50"
              title={n <= (rating?.rating ?? 0) ? 'Click to clear rating' : `Rate ${n} ${n === 1 ? 'star' : 'stars'}`}
            >
              <Star
                size={14}
                className={n <= (rating?.rating ?? 0) ? 'fill-amber-400 text-amber-400' : 'text-white/40'}
              />
            </button>
          ))}
          <div className="w-px h-4 bg-white/20 mx-1.5" />
          <button
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();
              if (isNotInterested) {
                clearRatingMut.mutate();
              } else {
                setRatingMut.mutate(1);
              }
            }}
            disabled={setRatingMut.isPending || clearRatingMut.isPending}
            className="p-0.5 transition-transform hover:scale-110 disabled:opacity-50"
            title={isNotInterested ? 'Show this image again' : 'Not interested — remove from suggestions'}
            aria-label={isNotInterested ? 'Show this image again' : 'Not interested'}
          >
            <ThumbsDown size={14} className={isNotInterested ? 'fill-rose-500 text-rose-500' : 'text-white/40'} />
          </button>
          <button
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();
              favMut.mutate();
            }}
            className="p-0.5 transition-transform hover:scale-110"
            title="Toggle favorite"
          >
            <Heart size={14} className={favorite ? 'fill-red-500 text-red-500' : 'text-white/40'} />
          </button>
        </div>
        {item.gallery_id && (
          <span className="mt-1.5 text-[10px] text-blue-400/90">Open collection</span>
        )}
      </div>
    </div>
  );

  if (item.gallery_id) {
    return (
      <Link
        to={`/galleries/${item.gallery_id}?focus=${item.id}`}
        className="block"
        title={item.reasons.join(' · ')}
        onClick={() => setId && eventMut.mutate({ event: 'open' })}
      >
        {body}
      </Link>
    );
  }
  return (
    <a
      href={item.web_path}
      target="_blank"
      rel="noreferrer"
      className="block"
      title={item.reasons.join(' · ')}
      onClick={() => setId && eventMut.mutate({ event: 'open' })}
    >
      {body}
    </a>
  );
}

export function SimilarPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const queryClient = useQueryClient();
  const [copied, setCopied] = useState(false);

  const idsRaw = searchParams.get('ids') ?? '';
  const ids = useMemo(() => decodeIds(idsRaw), [idsRaw]);
  const idsValid = ids !== null && ids.length > 0;

  // With an explicit set, recommend for that set; otherwise fall back to the
  // favorites-consensus mode (common ground across all favorited images).
  const { data, isLoading, isError, error, refetch, isFetching } = useQuery({
    queryKey: ['similar', idsValid ? 'ids' : 'favorites', idsRaw],
    queryFn: () => (idsValid ? similar.byIds(ids!) : similar.byFavorites()),
    enabled: true,
  });

  const resetProfileMut = useMutation({
    mutationFn: () => profileApi.reset(),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['similar'] }),
  });

  const handleCopyLink = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      setCopied(false);
    }
  };

  const clearIds = () => {
    setSearchParams({}, { replace: true });
  };

  const profile = data?.profile;
  const seed = data?.seed;
  const mode = data?.mode ?? (idsValid ? 'multi' : 'favorites');
  const isFavoritesMode = mode === 'favorites';
  const noFavorites = isError && (error as { status?: number })?.status === 404;

  return (
    <>
      <PageHeader
        title="Similar Images"
        description={
          profile
            ? profile.ready
              ? isFavoritesMode
                ? `Common ground across your favorites — tuned to your taste (${profile.n_likes} liked, ${profile.n_dislikes} disliked).`
                : `Tuned to your taste — ${profile.n_likes} liked, ${profile.n_dislikes} disliked.`
              : 'Your profile is still learning. Rate a few images to personalize suggestions.'
            : isFavoritesMode
              ? 'Suggestions based on what your favorites have in common.'
              : 'Recommended set shared via a link.'
        }
      >
        {data?.ids_b64 && (
          <Button variant="secondary" size="sm" onClick={handleCopyLink}>
            {copied ? <RefreshCw size={14} /> : <LinkIcon size={14} />}
            {copied ? 'Copied!' : 'Copy Link'}
          </Button>
        )}
        {profile && (
          <Badge variant={profile.ready ? 'success' : 'info'} className="gap-1">
            {profile.ready ? 'Tuned' : 'Learning'}
            <span className="opacity-70">· {profile.n_likes} likes</span>
          </Badge>
        )}
        {profile && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => resetProfileMut.mutate()}
            disabled={resetProfileMut.isPending}
          >
            <Trash2 size={14} /> Reset Profile
          </Button>
        )}
      </PageHeader>

      {isLoading ? (
        <Spinner />
      ) : noFavorites ? (
        <EmptyState message="You haven't favorited any images yet. Favorite a few images and this page will find their common ground for you." />
      ) : isError ? (
        <div className="space-y-4">
          <EmptyState message="Couldn't load recommendations." />
          <p role="alert" className="text-center text-sm text-red-400">
            {error instanceof Error ? error.message : 'An unexpected error occurred.'}
          </p>
          <div className="flex justify-center">
            <Button variant="ghost" size="sm" onClick={() => refetch()}>
              <RefreshCw size={14} /> Try again
            </Button>
          </div>
        </div>
      ) : !data || data.data.length === 0 ? (
        <EmptyState message={isFavoritesMode ? 'No suggestions found — embed more images, or favorite a wider variety.' : 'No similar images found — embeddings are still being built in the background.'} />
      ) : (
        <div className="space-y-8">
          {isFavoritesMode && data.seeds && data.seeds.length > 0 ? (
            <div className="rounded-lg border border-zinc-800 bg-zinc-900/30 p-4">
              <div className="flex items-center gap-2 text-xs text-zinc-500 mb-3">
                <Sparkles size={12} className="text-blue-400" />
                <span className="uppercase tracking-widest text-[10px]">
                  Based on {data.seeds.filter((s) => s.embedded).length} of {data.seeds.length} favorites
                </span>
                {data.seeds.some((s) => !s.embedded) && (
                  <Badge variant="warning">{data.seeds.filter((s) => !s.embedded).length} not embedded yet</Badge>
                )}
              </div>
              <div className="flex gap-2 overflow-x-auto pb-1">
                {data.seeds.map((s) => (
                  <PreviewImage
                    key={s.id}
                    sources={[
                      s.filename ? thumbnailUrl(s.filename) : '',
                      s.thumbnail_path,
                      s.web_path,
                      s.filename ? imageUrl(s.filename) : '',
                    ].filter(Boolean)}
                    alt={`Favorite seed ${s.id}`}
                    title={s.embedded ? undefined : 'Not embedded yet'}
                    className={cn(
                      'h-16 w-12 flex-none object-cover rounded-md border border-zinc-700',
                      !s.embedded && 'opacity-40'
                    )}
                  />
                ))}
              </div>
              {data.common_tags && data.common_tags.length > 0 && (
                <div className="flex flex-wrap gap-1 mt-3">
                  <span className="text-[10px] text-zinc-500 mr-1 self-center">In common:</span>
                  {data.common_tags.slice(0, 12).map((t) => (
                    <span key={t} className="text-[10px] px-1.5 py-0.5 rounded bg-zinc-800 text-zinc-400">
                      {t}
                    </span>
                  ))}
                </div>
              )}
            </div>
          ) : (
            seed &&
            seed.web_path && (
              <div className="rounded-lg border border-zinc-800 bg-zinc-900/30 p-4 flex items-center gap-4">
                <img
                  src={seed.thumbnail_path || (seed.filename ? thumbnailUrl(seed.filename) : undefined) || seed.web_path || undefined}
                  alt={seed.filename}
                  className="h-20 w-16 object-cover rounded-md border border-zinc-700"
                />
                <div className="min-w-0">
                  <div className="flex items-center gap-2 text-xs text-zinc-500 mb-1">
                    <Sparkles size={12} className="text-blue-400" />
                    <span className="uppercase tracking-widest text-[10px]">Seed — because you liked this</span>
                    {seed.embedded ? (
                      <Badge variant="success">Embedded</Badge>
                    ) : (
                      <Badge variant="warning">Not embedded yet</Badge>
                    )}
                  </div>
                  <p className="text-sm text-zinc-300 truncate">{seed.filename}</p>
                  {seed.tags && seed.tags.length > 0 && (
                    <div className="flex flex-wrap gap-1 mt-1.5">
                      {seed.tags.slice(0, 8).map((t) => (
                        <span key={t} className="text-[10px] px-1.5 py-0.5 rounded bg-zinc-800 text-zinc-400">
                          {t}
                        </span>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            )
          )}

          <div className={cn('grid gap-3 grid-cols-[repeat(auto-fill,minmax(180px,1fr))]', isFetching && 'opacity-60 transition-opacity')}>
            {data.data.map((item) => (
              <SimilarTile key={item.id} item={item} setId={data.recommendation_set_id} />
            ))}
          </div>

          <div className="flex justify-end">
            {idsValid && (
              <Button variant="ghost" size="sm" onClick={clearIds}>
                Clear set
              </Button>
            )}
          </div>
        </div>
      )}
    </>
  );
}
