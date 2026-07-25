import { useEffect, useState } from 'react'

const CATEGORIES = ['All', 'Technology', 'Science', 'Culture', 'Education']
const API_URL = 'http://localhost:3030'

type ApiPost = {
  slug: string
  title: string
  content: string
  tags: string[]
  author: string
}

type UpdatePostRequest = {
  title: string
  content: string
  tags: string[]
  author: string
}

type NotFoundSlugResponse = {
  error: string
  suggestions: string[]
}

type RelatedPost = {
  slug: string
  title: string
  similarity: number
}

type Post = {
  id: number
  slug: string
  category: string
  title: string
  excerpt: string
  author: string
  date: string
  readTime: string
}

const INITIAL_POSTS = [
  {
    id: 1,
    slug: 'ai-learning',
    category: 'Technology',
    title: 'How AI is changing the way we learn',
    excerpt: 'Personalized learning systems powered by AI are beginning to transform education, from school classrooms to university lectures.',
    author: 'Anna Sokolova',
    date: 'July 18, 2025',
    readTime: '6 min',
  },
  {
    id: 2,
    slug: 'carbon-neutrality',
    category: 'Science',
    title: 'Carbon neutrality: what the latest climate report says',
    excerpt: 'Scientists confirm that humanity has limited time to reduce greenhouse gas emissions and avoid the most serious consequences.',
    author: 'Michael Petrov',
    date: 'July 14, 2025',
    readTime: '8 min',
  },
  {
    id: 3,
    slug: 'long-novel',
    category: 'Culture',
    title: 'The return of the long novel',
    excerpt: 'Despite predictions about short-form content, readers are once again choosing large literary works and slower reading.',
    author: 'Ekaterina Volkova',
    date: 'July 10, 2025',
    readTime: '5 min',
  },
  {
    id: 4,
    slug: 'finnish-education',
    category: 'Education',
    title: 'The Finnish education model: five useful principles',
    excerpt: 'A short look at what makes Finnish schools effective and which ideas can be adapted in other learning systems.',
    author: 'Dmitry Ivanov',
    date: 'July 5, 2025',
    readTime: '7 min',
  },
]

type User = { username: string; email: string; password: string }
type AuthResponse = { token: string; username: string; email: string }
type View = 'blog' | 'login' | 'register' | 'new-post' | 'edit-post'

function formatDate(date: Date) {
  return date.toLocaleDateString('en-US', { day: 'numeric', month: 'long', year: 'numeric' })
}

function estimateReadTime(text: string) {
  const words = text.trim().split(/\s+/).length
  return `${Math.max(1, Math.round(words / 200))} min`
}

function createSlug(title: string) {
  return title
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/gi, '-')
    .replace(/^-|-$/g, '') || `post-${Date.now()}`
}

function apiPostToPost(post: ApiPost, index: number): Post {
  return {
    id: index + 1,
    slug: post.slug,
    category: post.tags?.[0] || 'Technology',
    title: post.title,
    excerpt: post.content,
    author: post.author,
    date: formatDate(new Date()),
    readTime: estimateReadTime(post.content),
  }
}

// ── Auth forms ────────────────────────────────────────────────────────────────

function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-white flex items-center justify-center px-5">
      <div className="w-full max-w-sm">{children}</div>
    </div>
  )
}

function Input({ label, ...props }: { label: string } & React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <div>
      <label className="block text-xs font-medium text-gray-500 mb-1.5">{label}</label>
      <input
        {...props}
        className="w-full border border-gray-300 rounded px-3 py-2.5 text-sm focus:outline-none focus:border-green-500 transition-colors"
      />
    </div>
  )
}

function LoginForm({ onLogin, onSwitch }: { onLogin: (u: User, token: string) => void; onSwitch: () => void }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError('')

    const response = await fetch(`${API_URL}/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: '', email, password }),
    })

    if (!response.ok) {
      setError('Incorrect email or password.')
      return
    }

    const data: AuthResponse = await response.json()
    onLogin({ username: data.username, email: data.email, password: '' }, data.token)
  }

  return (
    <AuthLayout>
      <div className="mb-8">
        <span className="text-2xl font-black tracking-tight text-black">Blog<span className="text-green-500">Hub</span></span>
      </div>
      <h2 className="text-xl font-bold text-black mb-1">Login</h2>
      <p className="text-sm text-gray-400 mb-6">Sign in to publish articles</p>
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <Input label="Email" type="email" value={email} onChange={e => setEmail(e.target.value)} required placeholder="you@example.com" />
        <Input label="Password" type="password" value={password} onChange={e => setPassword(e.target.value)} required placeholder="••••••" />
        {error && <p className="text-xs text-red-500">{error}</p>}
        <button type="submit" className="bg-green-500 hover:bg-green-600 text-white text-sm font-semibold py-2.5 rounded transition-colors">
          Login
        </button>
      </form>
      <p className="text-xs text-gray-400 text-center mt-5">
        No account?{' '}
        <button onClick={onSwitch} className="text-black font-medium underline hover:text-green-500 transition-colors">
          Register
        </button>
      </p>
    </AuthLayout>
  )
}

function RegisterForm({ onRegister, onSwitch }: { onRegister: (u: User) => void; onSwitch: () => void }) {
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (password.length < 6) { setError('Password must be at least 6 characters.'); return }

    const user: User = { username, email, password }
    const response = await fetch(`${API_URL}/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(user),
    })

    if (!response.ok) {
      setError('Could not create account.')
      return
    }

    onRegister(user)
  }

  return (
    <AuthLayout>
      <div className="mb-8">
        <span className="text-2xl font-black tracking-tight text-black">Blog<span className="text-green-500">Hub</span></span>
      </div>
      <h2 className="text-xl font-bold text-black mb-1">Register</h2>
      <p className="text-sm text-gray-400 mb-6">Create an author account</p>
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <Input label="Username" type="text" value={username} onChange={e => setUsername(e.target.value)} required placeholder="jane" />
        <Input label="Email" type="email" value={email} onChange={e => setEmail(e.target.value)} required placeholder="you@example.com" />
        <Input label="Password" type="password" value={password} onChange={e => setPassword(e.target.value)} required placeholder="at least 6 characters" />
        {error && <p className="text-xs text-red-500">{error}</p>}
        <button type="submit" className="bg-green-500 hover:bg-green-600 text-white text-sm font-semibold py-2.5 rounded transition-colors">
          Create account
        </button>
      </form>
      <p className="text-xs text-gray-400 text-center mt-5">
        Already have an account?{' '}
        <button onClick={onSwitch} className="text-black font-medium underline hover:text-green-500 transition-colors">
          Login
        </button>
      </p>
    </AuthLayout>
  )
}

// ── New post form ─────────────────────────────────────────────────────────────

function PostForm({
  author,
  initialPost,
  onSave,
  onCancel,
}: {
  author: string
  initialPost?: Post
  onSave: (p: ApiPost) => Promise<void>
  onCancel: () => void
}) {
  const [title, setTitle] = useState(initialPost?.title || '')
  const [category, setCategory] = useState(initialPost?.category || 'Technology')
  const [excerpt, setExcerpt] = useState(initialPost?.excerpt || '')
  const [error, setError] = useState('')
  const isEditing = Boolean(initialPost)

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!title.trim() || !excerpt.trim()) { setError('Please fill in all fields.'); return }
    onSave({
      slug: initialPost?.slug || createSlug(title),
      title: title.trim(),
      content: excerpt.trim(),
      tags: [category],
      author,
    }).catch(() => setError('Could not save the article. Check that the backend is running.'))
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white border-b border-gray-200">
        <div className="max-w-2xl mx-auto px-5 h-14 flex items-center justify-between">
          <span className="text-xl font-black tracking-tight text-black">Blog<span className="text-green-500">Hub</span></span>
          <button onClick={onCancel} className="text-xs text-gray-400 hover:text-black transition-colors">← Back</button>
        </div>
      </header>
      <main className="max-w-2xl mx-auto px-5 py-10">
        <h2 className="text-2xl font-bold text-black mb-8">{isEditing ? 'Edit article' : 'New article'}</h2>
        <form onSubmit={handleSubmit} className="bg-white border border-gray-200 rounded-lg p-6 flex flex-col gap-5">
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1.5">Title</label>
            <input
              type="text"
              value={title}
              onChange={e => setTitle(e.target.value)}
              placeholder="Enter a title"
              className="w-full border border-gray-300 rounded px-3 py-2.5 text-sm focus:outline-none focus:border-green-500 transition-colors"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1.5">Category</label>
            <select
              value={category}
              onChange={e => setCategory(e.target.value)}
              className="w-full border border-gray-300 rounded px-3 py-2.5 text-sm focus:outline-none focus:border-green-500 transition-colors bg-white"
            >
              {CATEGORIES.filter(c => c !== 'All').map(c => <option key={c}>{c}</option>)}
            </select>
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1.5">Article text</label>
            <textarea
              value={excerpt}
              onChange={e => setExcerpt(e.target.value)}
              rows={6}
              placeholder="Write your article..."
              className="w-full border border-gray-300 rounded px-3 py-2.5 text-sm focus:outline-none focus:border-green-500 transition-colors resize-none leading-relaxed"
            />
          </div>
          <div className="text-xs text-gray-400 bg-gray-50 rounded px-3 py-2">
            Author: <span className="text-gray-600 font-medium">{author}</span>
          </div>
          {error && <p className="text-xs text-red-500">{error}</p>}
          <div className="flex gap-3">
            <button type="submit" className="flex-1 bg-green-500 hover:bg-green-600 text-white text-sm font-semibold py-2.5 rounded transition-colors">
              {isEditing ? 'Save' : 'Publish'}
            </button>
            <button type="button" onClick={onCancel} className="px-5 text-sm text-gray-500 border border-gray-300 rounded hover:border-gray-400 transition-colors">
              Cancel
            </button>
          </div>
        </form>
      </main>
    </div>
  )
}

// ── Main blog ─────────────────────────────────────────────────────────────────

export default function App() {
  const [posts, setPosts] = useState<Post[]>(INITIAL_POSTS)
  const [activeCategory, setActiveCategory] = useState('All')
  const [currentUser, setCurrentUser] = useState<User | null>(null)
  const [authToken, setAuthToken] = useState('')
  const [view, setView] = useState<View>('blog')
  const [editingPost, setEditingPost] = useState<Post | null>(null)
  const [searchSlug, setSearchSlug] = useState('')
  const [foundPost, setFoundPost] = useState<Post | null>(null)
  const [suggestions, setSuggestions] = useState<string[]>([])
  const [autocompleteSuggestions, setAutocompleteSuggestions] = useState<string[]>([])
  const [searchError, setSearchError] = useState('')
  const [relatedSlug, setRelatedSlug] = useState('')
  const [relatedPosts, setRelatedPosts] = useState<RelatedPost[]>([])
  const [relatedError, setRelatedError] = useState('')

  useEffect(() => {
    fetch(`${API_URL}/posts`)
      .then(response => {
        if (!response.ok) throw new Error('Failed to load posts')
        return response.json()
      })
      .then((apiPosts: ApiPost[]) => {
        setPosts(apiPosts.map(apiPostToPost))
      })
      .catch(() => {
        setPosts(INITIAL_POSTS)
      })
  }, [])

  const filtered = activeCategory === 'All' ? posts : posts.filter(p => p.category === activeCategory)

  function handleLogin(user: User, token: string) { setCurrentUser(user); setAuthToken(token); setView('blog') }
  function handleRegister(user: User) { setCurrentUser(user); setView('login') }
  function handleLogout() { setCurrentUser(null); setAuthToken(''); setEditingPost(null); setView('blog') }
  async function handleAddPost(post: ApiPost) {
    const response = await fetch(`${API_URL}/posts`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${authToken}`,
      },
      body: JSON.stringify(post),
    })

    if (!response.ok) throw new Error('Failed to create post')

    const createdPost: ApiPost = await response.json()
    setPosts(prev => [apiPostToPost(createdPost, prev.length), ...prev])
    setView('blog')
    setActiveCategory('All')
  }

  function startEditing(post: Post) {
    setEditingPost(post)
    setView('edit-post')
  }

  async function handleSearchInput(value: string) {
    setSearchSlug(value)

    const prefix = value.trim()
    if (!prefix) {
      setAutocompleteSuggestions([])
      return
    }

    try {
      const response = await fetch(`${API_URL}/posts/autocomplete?prefix=${encodeURIComponent(prefix)}`)
      if (!response.ok) throw new Error('Failed to load autocomplete suggestions')

      const data: string[] = await response.json()
      setAutocompleteSuggestions(data)
    } catch {
      setAutocompleteSuggestions([])
    }
  }

  async function handleSlugSearch(e: React.FormEvent) {
    e.preventDefault()

    const slug = searchSlug.trim()
    if (!slug) return

    setFoundPost(null)
    setSuggestions([])
    setAutocompleteSuggestions([])
    setSearchError('')

    const response = await fetch(`${API_URL}/posts/${slug}`, {
      headers: {
        Authorization: `Bearer ${authToken}`,
      },
    })

    if (response.ok) {
      const apiPost: ApiPost = await response.json()
      setFoundPost(apiPostToPost(apiPost, 0))
      return
    }

    if (response.status === 404) {
      const data: NotFoundSlugResponse = await response.json()
      setSearchError(data.error)
      setSuggestions(data.suggestions || [])
      return
    }

    setSearchError('Search failed.')
  }

  async function handleLoadRelated(post: Post) {
    setRelatedSlug(post.slug)
    setRelatedPosts([])
    setRelatedError('')

    try {
      const response = await fetch(`${API_URL}/posts/${post.slug}/related`, {
        headers: authToken ? { Authorization: `Bearer ${authToken}` } : undefined,
      })

      if (!response.ok) throw new Error('Failed to load related posts')

      const data: RelatedPost[] = await response.json()
      setRelatedPosts(data)
    } catch {
      setRelatedError('Related posts are unavailable.')
    }
  }

  async function handleUpdatePost(post: ApiPost) {
    const updatePostRequest: UpdatePostRequest = {
      title: post.title,
      content: post.content,
      tags: post.tags,
      author: post.author,
    }

    const response = await fetch(`${API_URL}/posts/${post.slug}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${authToken}`,
      },
      body: JSON.stringify(updatePostRequest),
    })

    if (!response.ok) throw new Error('Failed to update post')

    const updatedPost: ApiPost = await response.json()
    setPosts(prev => prev.map(existing => (
      existing.slug === post.slug ? apiPostToPost(updatedPost, existing.id - 1) : existing
    )))
    setEditingPost(null)
    setView('blog')
  }

  if (view === 'login') return <LoginForm onLogin={handleLogin} onSwitch={() => setView('register')} />
  if (view === 'register') return <RegisterForm onRegister={handleRegister} onSwitch={() => setView('login')} />
  if (view === 'new-post' && currentUser) return <PostForm author={currentUser.email} onSave={handleAddPost} onCancel={() => setView('blog')} />
  if (view === 'edit-post' && currentUser && editingPost) {
    return <PostForm author={currentUser.email} initialPost={editingPost} onSave={handleUpdatePost} onCancel={() => { setEditingPost(null); setView('blog') }} />
  }

  return (
    <div className="min-h-screen bg-white">

      {/* NAV */}
      <header className="border-b border-gray-200 bg-white sticky top-0 z-10">
        <div className="max-w-3xl mx-auto px-5 h-14 flex items-center justify-between">
          <span className="text-xl font-black tracking-tight text-black">Blog<span className="text-green-500">Hub</span></span>
          <div className="flex items-center gap-3">
            {currentUser ? (
              <>
                <span className="text-xs text-gray-400 hidden sm:block">{currentUser.username}</span>
                <button
                  onClick={() => setView('new-post')}
                  className="text-xs font-semibold bg-green-500 hover:bg-green-600 text-white px-4 py-1.5 rounded transition-colors"
                >
                  + Write
                </button>
                <button onClick={handleLogout} className="text-xs text-gray-400 hover:text-black transition-colors">
                  Logout
                </button>
              </>
            ) : (
              <button
                onClick={() => setView('login')}
                className="text-xs font-semibold border border-gray-300 text-gray-600 px-4 py-1.5 rounded hover:border-black hover:text-black transition-colors"
              >
                Login
              </button>
            )}
          </div>
        </div>
      </header>

      <main className="max-w-3xl mx-auto px-5 py-10">

        {/* TITLE */}
        <div className="mb-10 pb-6 border-b border-gray-200">
          <h1 className="text-3xl font-bold text-black">Articles</h1>
          <p className="text-gray-400 mt-1 text-sm">An author's view on science, technology, and culture.</p>
        </div>

        {/* SLUG SEARCH */}
        <form onSubmit={handleSlugSearch} className="mb-8 flex gap-2">
          <input
            type="text"
            value={searchSlug}
            onChange={e => handleSearchInput(e.target.value)}
            placeholder="Find an article by slug"
            className="flex-1 border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:border-green-500 transition-colors"
          />
          <button type="submit" className="bg-green-500 hover:bg-green-600 text-white text-sm font-semibold px-4 py-2 rounded transition-colors">
            Search
          </button>
        </form>

        {autocompleteSuggestions.length > 0 && (
          <div className="mb-8 flex flex-wrap gap-2">
            {autocompleteSuggestions.map(slug => (
              <button
                key={slug}
                type="button"
                onClick={() => {
                  setSearchSlug(slug)
                  setAutocompleteSuggestions([])
                }}
                className="text-xs font-medium text-green-600 border border-green-200 rounded px-3 py-1 hover:border-green-500 transition-colors"
              >
                {slug}
              </button>
            ))}
          </div>
        )}

        {(foundPost || searchError) && (
          <div className="mb-8 border border-gray-200 rounded p-4">
            {foundPost ? (
              <>
                <p className="text-xs font-semibold text-green-500 uppercase tracking-wide mb-2">Found</p>
                <h2 className="text-lg font-bold text-black leading-snug mb-2">{foundPost.title}</h2>
                <p className="text-sm text-gray-500 leading-relaxed mb-3">{foundPost.excerpt}</p>
                <p className="text-xs text-gray-400">{foundPost.author}</p>
              </>
            ) : (
              <>
                <p className="text-sm font-semibold text-black mb-3">{searchError}</p>
                {suggestions.length > 0 ? (
                  <div>
                    <p className="text-xs text-gray-400 mb-2">Did you mean?</p>
                    <div className="flex flex-wrap gap-2">
                      {suggestions.map(slug => (
                        <button
                          key={slug}
                          type="button"
                          onClick={() => setSearchSlug(slug)}
                          className="text-xs font-medium text-green-600 border border-green-200 rounded px-3 py-1 hover:border-green-500 transition-colors"
                        >
                          {slug}
                        </button>
                      ))}
                    </div>
                  </div>
                ) : (
                  <p className="text-xs text-gray-400">No similar slugs found.</p>
                )}
              </>
            )}
          </div>
        )}

        {(relatedSlug || relatedError) && (
          <div className="mb-8 border border-gray-200 rounded p-4">
            <p className="text-xs font-semibold text-green-500 uppercase tracking-wide mb-3">
              Related posts{relatedSlug ? ` for ${relatedSlug}` : ''}
            </p>
            {relatedError ? (
              <p className="text-sm text-gray-500">{relatedError}</p>
            ) : relatedPosts.length > 0 ? (
              <div className="flex flex-col gap-2">
                {relatedPosts.map(post => (
                  <div key={post.slug} className="flex items-center justify-between gap-3 text-sm">
                    <span className="font-medium text-black">{post.title}</span>
                    <span className="text-xs text-gray-400">{post.similarity.toFixed(2)}</span>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-sm text-gray-500">No related posts found.</p>
            )}
          </div>
        )}

        {/* FILTER */}
        <div className="flex gap-2 flex-wrap mb-8">
          {CATEGORIES.map(cat => (
            <button
              key={cat}
              onClick={() => setActiveCategory(cat)}
              className={`text-xs px-3 py-1.5 rounded border transition-colors duration-150 font-medium ${
                activeCategory === cat
                  ? 'bg-black text-white border-black'
                  : 'bg-white text-gray-500 border-gray-300 hover:border-gray-500 hover:text-black'
              }`}
            >
              {cat}
            </button>
          ))}
        </div>

        {/* POSTS */}
        <div className="divide-y divide-gray-100">
          {filtered.map(post => (
            <article key={post.id} className="py-6">
              <div className="flex items-center gap-2 mb-2">
                <span className="text-[11px] font-semibold text-green-500 uppercase tracking-wide">
                  {post.category}
                </span>
                <span className="text-gray-300">·</span>
                <span className="text-xs text-gray-400">{post.date}</span>
                <span className="text-gray-300">·</span>
                <span className="text-xs text-gray-400">{post.readTime} read</span>
              </div>
              <h2 className="text-lg font-bold text-black leading-snug mb-2">{post.title}</h2>
              <p className="text-sm text-gray-500 leading-relaxed mb-3">{post.excerpt}</p>
              <div className="flex items-center justify-between gap-3">
                <p className="text-xs text-gray-400">{post.author}</p>
                <div className="flex items-center gap-2">
                  <button
                    onClick={() => handleLoadRelated(post)}
                    className="text-xs font-medium text-gray-500 border border-gray-300 rounded px-3 py-1 hover:border-green-500 hover:text-green-600 transition-colors"
                  >
                    Related
                  </button>
                  {currentUser?.email === post.author && (
                    <button
                      onClick={() => startEditing(post)}
                      className="text-xs font-medium text-gray-500 border border-gray-300 rounded px-3 py-1 hover:border-green-500 hover:text-green-600 transition-colors"
                    >
                      Edit
                    </button>
                  )}
                </div>
              </div>
            </article>
          ))}
        </div>

        {filtered.length === 0 && (
          <p className="text-gray-400 text-sm py-12 text-center">There are no articles in this category yet.</p>
        )}
      </main>

      <footer className="border-t border-gray-200 mt-4">
        <div className="max-w-3xl mx-auto px-5 py-6 flex items-center justify-between text-xs text-gray-400">
          <span className="font-black text-black text-sm">Blog<span className="text-green-500">Hub</span></span>
          <span>Learning project · 2025</span>
        </div>
      </footer>
    </div>
  )
}
