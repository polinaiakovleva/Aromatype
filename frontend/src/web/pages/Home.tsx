import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { listPerfumes } from '../../api/perfumes'
import { PerfumeCard } from '../components/PerfumeCard'
import { Loader } from '../components/Loader'
import { LeafIcon } from '../components/icons'
import { useAromaType } from '../context/AromaTypeContext'
import { TYPE_LABELS, getAromaTypeColor } from '../../pages/AromaTypeResult'
import type { Perfume } from '../../types/api'

function HeroSkeleton() {
  return (
    <section className="hero hero--skeleton" aria-hidden="true">
      <div className="hero__accent-orb" />
      <div className="hero__skeleton-bar hero__skeleton-bar--eyebrow" />
      <div className="hero__skeleton-bar hero__skeleton-bar--title" />
      <div className="hero__skeleton-bar hero__skeleton-bar--sub" />
      <div className="hero__actions">
        <div className="hero__skeleton-bar hero__skeleton-bar--btn" />
        <div className="hero__skeleton-bar hero__skeleton-bar--btn" />
      </div>
    </section>
  )
}

export function Home() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { aromaType, loading: aromaLoading } = useAromaType()
  const [featured, setFeatured] = useState<Perfume[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const id = searchParams.get('perfume_id')
    if (id) navigate(`/perfume/${id}`, { replace: true })
  }, [searchParams, navigate])

  useEffect(() => {
    listPerfumes()
      .then((all) => setFeatured(all.slice(0, 6)))
      .catch(() => setFeatured([]))
      .finally(() => setLoading(false))
  }, [])

  const hasAromaType = aromaType?.has_result && aromaType.type
  const typeColor = hasAromaType ? getAromaTypeColor(aromaType.type!) : null
  const matchingIds = useMemo(() => new Set(aromaType?.matchingPerfumeIds ?? []), [aromaType])

  return (
    <main className="page">
      {aromaLoading ? (
        <HeroSkeleton />
      ) : (
        <section className="hero">
          <div className="hero__accent-orb" />

          {hasAromaType ? (
            <>
              <span className="hero__eyebrow" style={{ color: typeColor!.color }}>Твой аромотип</span>
              <h1 className="hero__title" style={{ color: typeColor!.color }}>
                {TYPE_LABELS[aromaType!.type!] ?? aromaType!.type}
              </h1>
              <p className="hero__sub">
                Подобрали парфюмы, которые раскрываются на твоей коже лучше всего.
              </p>
              <div className="hero__actions">
                <button
                  className="btn btn--primary"
                  style={{ background: typeColor!.color }}
                  onClick={() =>
                    navigate('/aroma-type-result', {
                      state: {
                        result: {
                          type: aromaType!.type,
                          explanation: aromaType!.explanation ?? '',
                          families: aromaType!.families ?? [],
                          recommendations: aromaType!.recommendations ?? [],
                        },
                      },
                    })
                  }
                >
                  Смотреть рекомендации
                </button>
                <button className="btn btn--outline" onClick={() => navigate('/catalog')}>Каталог</button>
              </div>
            </>
          ) : (
            <>
              <span className="hero__eyebrow">Аромат, подобранный по твоей биологии</span>
              <h1 className="hero__title">Найди свой <em>аромотип</em></h1>
              <p className="hero__sub">
                Температура кожи, стойкость аромата, реакция на косметику — 8 вопросов
                о твоей физиологии определяют, какие ноты раскроются на тебе лучше всего.
              </p>
              <div className="hero__actions">
                <button className="btn btn--primary" onClick={() => navigate('/aroma-type-survey')}>
                  Пройти опрос
                </button>
                <button className="btn btn--outline" onClick={() => navigate('/catalog')}>Открыть каталог</button>
              </div>
            </>
          )}
        </section>
      )}

      {!aromaLoading && !hasAromaType && (
        <section className="how-it-works">
          <div className="how-it-works__step">
            <span className="how-it-works__num">1</span>
            <p className="how-it-works__label">Пройди опрос о коже и физиологии</p>
          </div>
          <div className="divider" />
          <div className="how-it-works__step">
            <span className="how-it-works__num">2</span>
            <p className="how-it-works__label">Узнай свой аромотип</p>
          </div>
          <div className="divider" />
          <div className="how-it-works__step">
            <span className="how-it-works__num">3</span>
            <p className="how-it-works__label">Получи персональные рекомендации</p>
          </div>
        </section>
      )}

      <section className="section-gap">
        <h2 className="section-title">Новинки</h2>
        {loading ? (
          <Loader text="Загружаем ароматы…" />
        ) : featured.length === 0 ? (
          <div className="empty-state">
            <span className="empty-state__icon"><LeafIcon /></span>
            <p className="empty-state__sub">Каталог пока недоступен</p>
          </div>
        ) : (
          <div className="catalog-grid">
            {featured.map((p, i) => (
              <PerfumeCard
                key={p.id}
                perfume={p}
                index={i}
                aromaMatchColor={hasAromaType && matchingIds.has(p.id) ? typeColor!.color : undefined}
              />
            ))}
          </div>
        )}
        {!loading && featured.length > 0 && (
          <button className="btn btn--outline btn--full" style={{ marginTop: 16 }} onClick={() => navigate('/catalog')}>
            Весь каталог
          </button>
        )}
      </section>
    </main>
  )
}
