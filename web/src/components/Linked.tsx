/** Text a person wrote, with web addresses made clickable. */
export function Linked({ text }: { text: string }) {
  return (
    <>
      {text.split(/(https?:\/\/[^\s<>"]+)/).map((part, i) =>
        i % 2 ? <a key={i} href={part} target="_blank" rel="noreferrer noopener">{part}</a> : part)}
    </>
  )
}
