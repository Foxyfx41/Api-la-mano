import { useEffect, useState } from 'react'
import './App.css'

function App() {
  const [artists, setArtists] = useState([])
  const [enEdition, setEnEdition] = useState(null) // id de la ligne en cours de modification

  useEffect(() => {
    fetch('/api/artists')
      .then((res) => {
        if (!res.ok) throw new Error(`Erreur ${res.status}`)
        return res.json()
      })
      .then((data) => setArtists(data))
      .catch((e) => console.error(e))
  }, [])

  // remplace un seul artiste dans la liste
  const remplacer = (id, valeur) =>
    setArtists((liste) => liste.map((a) => (a.id === id ? valeur : a)))

  async function modifier(artist, changements) {
    const copie = artist // 1. copie d'avant
    remplacer(artist.id, { ...artist, ...changements }) // 2. affichage immédiat

    try {
      const res = await fetch(`/api/artists/${artist.id}`, { // 3. envoi
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(changements),
      })
      if (!res.ok) throw new Error(`Erreur ${res.status}`)
      remplacer(artist.id, await res.json()) // 4a. confirmé
    } catch (e) {
      remplacer(artist.id, copie) // 4b. retour en arrière
      alert('Modification annulée : ' + e.message)
    }
  }

  function enregistrer(e, artist) {
    e.preventDefault()
    const form = e.target
    const changements = {
      name: form.elements.name.value,
      genre: form.elements.genre.value,
    }
    setEnEdition(null) // referme le formulaire
    modifier(artist, changements)
  }

  async function ajouter(e) {
    e.preventDefault() // empêche le rechargement de la page
    const form = e.target
    const nouveau = {
      name: form.elements.name.value,
      genre: form.elements.genre.value,
    }
    const tmpId = 'tmp-' + crypto.randomUUID()

    setArtists((liste) => [...liste, { ...nouveau, id: tmpId }]) // affichage immédiat
    form.reset()

    try {
      const res = await fetch('/api/artists', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(nouveau),
      })
      if (!res.ok) throw new Error(`Erreur ${res.status}`)
      remplacer(tmpId, await res.json()) // le vrai id remplace le temporaire
    } catch (err) {
      setArtists((liste) => liste.filter((a) => a.id !== tmpId)) // rollback
      alert('Ajout annulé : ' + err.message)
    }
  }

  async function supprimer(artist) {
    const position = artists.indexOf(artist) // pour le remettre au même endroit
    setArtists((liste) => liste.filter((a) => a.id !== artist.id)) // affichage immédiat

    try {
      const res = await fetch(`/api/artists/${artist.id}`, { method: 'DELETE' })
      if (!res.ok) throw new Error(`Erreur ${res.status}`) // 204 : rien à lire
    } catch (err) {
      setArtists((liste) => liste.toSpliced(position, 0, artist)) // rollback
      alert('Suppression annulée : ' + err.message)
    }
  }

  return (
    <main>
      <h1>Artistes</h1>
      <p>{artists.length} artiste(s)</p>
      <form onSubmit={ajouter}>
        <input name="name" placeholder="Nom" required />
        <input name="genre" placeholder="Genre" required />
        <button type="submit">Ajouter</button>
      </form>
      <ul>
        {artists.map((a) => (
          <li key={a.id}>
            {a.id === enEdition ? (
              <form onSubmit={(e) => enregistrer(e, a)}>
                <input name="name" defaultValue={a.name} required />
                <input name="genre" defaultValue={a.genre} required />
                <button type="submit">Enregistrer</button>
                <button type="button" onClick={() => setEnEdition(null)}>
                  Annuler
                </button>
              </form>
            ) : (
              <>
                {a.name} ({a.genre})
                <button
                  disabled={String(a.id).startsWith('tmp-')}
                  onClick={() => setEnEdition(a.id)}
                >
                  Modifier
                </button>
                <button
                  disabled={String(a.id).startsWith('tmp-')}
                  onClick={() => supprimer(a)}
                >
                  Supprimer
                </button>
              </>
            )}
          </li>
        ))}
      </ul>
    </main>
  )
}

export default App