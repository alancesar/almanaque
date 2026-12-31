// FIFA's terms ask for attribution and forbid implying a link with it. The player names come from
// a database and from Wikipedia, both under CC BY-SA 4.0, which asks for the author, the copyright
// notice, a link to the source and to the license, and a note that the data was changed.
export function SiteFooter() {
  const link = 'text-foreground underline underline-offset-2'

  return (
    <footer className="mt-auto border-t border-border">
      <div className="page-x flex flex-col gap-1 py-6 text-xs leading-5 text-muted-foreground">
        <p>
          Dados das partidas: FIFA. Fotos dos jogadores: FIFA e Wikimedia Commons, com o crédito junto de cada foto.
          Site independente, sem vínculo com a FIFA.
        </p>
        <p>
          Nomes dos jogadores:{' '}
          <a href="https://www.github.com/jfjelstul/worldcup" target="_blank" rel="noopener noreferrer" className={link}>
            Fjelstul World Cup Database
          </a>
          , © 2023 Joshua C. Fjelstul, Ph.D., licença{' '}
          <a href="https://creativecommons.org/licenses/by-sa/4.0/legalcode" target="_blank" rel="noopener noreferrer" className={link}>
            CC BY-SA 4.0
          </a>
          , com alterações.
        </p>
        <p>
          Nomes completos e nomes dos jogadores de 2023 e 2026:{' '}
          <a href="https://en.wikipedia.org" target="_blank" rel="noopener noreferrer" className={link}>
            Wikipedia
          </a>
          , licença{' '}
          <a href="https://creativecommons.org/licenses/by-sa/4.0/legalcode" target="_blank" rel="noopener noreferrer" className={link}>
            CC BY-SA 4.0
          </a>
          , com alterações.
        </p>
      </div>
    </footer>
  )
}
