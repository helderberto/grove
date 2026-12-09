export function SectionsLocalFirst() {
  return (
    <>
      <h2 id="local-first">Local-first</h2>
      <p>
        grove reads the session files your agents already keep on your disk. That is all it does
        with them.
      </p>
      <ul>
        <li>No network calls. grove never opens a connection.</li>
        <li>Nothing is sent anywhere, so there is no telemetry and no upload.</li>
        <li>No account and no API key.</li>
        <li>No port is opened, so nothing is exposed on the internet.</li>
      </ul>
      <p>
        grove only writes its own small files: your config and your favorites. Your sessions are
        read, never changed. When you pick one, grove hands over to the agent’s resume command, and
        from there the agent behaves as it always does, including whatever network access it needs
        to talk to its model.
      </p>
      <p>
        <code>grove mcp</code> follows the same rule. It talks only to the AI app that started it,
        over stdio, and opens no port. The app reads what it asks for, with secrets masked, and what
        it does next, such as sending text to its model, is up to that app.
      </p>
    </>
  );
}
