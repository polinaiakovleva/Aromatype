import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { listPerfumes } from '../api/perfumes'
import { PerfumeCard } from '../components/PerfumeCard'
import { Loader } from '../components/Loader'
import { LeafIcon } from '../components/icons'
import type { Perfume } from '../types/api'

export function Home() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const [featured, setFeatured] = useState<Perfume[]>([])
  const [loading, setLoading] = useState(true)

  // Deep-link из TMA: ?perfume_id=X → сразу открываем карточку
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

  return (
    <main className="page">
      {/* ── Hero ── */}
      <section className="hero">
        <div className="hero__accent-orb" />
        <span className="hero__eyebrow">Парфюмерия — твой стиль</span>
        <h1 className="hero__title">
          Найди <em>свой</em><br />парфюм
        </h1>
        <p className="hero__sub">
          Подбор по вашему вайбу и образу жизни с точностью 99%
        </p>
        <button
          className="btn btn--primary"
          onClick={() => navigate('/catalog')}
        >
          Открыть каталог
        </button>
      </section>

      {/* ── Новинки / Каталог ── */}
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
              <PerfumeCard key={p.id} perfume={p} index={i} />
            ))}
          </div>
        )}

        {!loading && featured.length > 0 && (
          <button
            className="btn btn--outline btn--full"
            style={{ marginTop: 16 }}
            onClick={() => navigate('/catalog')}
          >
            Весь каталог
          </button>
        )}
      </section>
    </main>
  )
}
