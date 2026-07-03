import { NotesBubbles } from 'aromatype'

export function Default() {
  return (
    <NotesBubbles
      top={['альдегиды', 'иланг-иланг', 'бергамот']}
      middle={['жасмин', 'роза', 'ирис']}
      base={['сандал', 'ваниль', 'мускус']}
    />
  )
}

export function TopNotesOnly() {
  return <NotesBubbles top={['цитрус', 'бергамот']} middle={[]} base={[]} />
}
