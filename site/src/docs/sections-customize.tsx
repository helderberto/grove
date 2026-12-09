import { themeRoles, themes } from '@/data/reference';
import styles from './docs.module.css';

export function SectionsCustomize() {
  return (
    <>
      <h2 id="config">Configuration</h2>
      <p>
        grove reads <code>$XDG_CONFIG_HOME/grove/config.toml</code>, or{' '}
        <code>~/.config/grove/config.toml</code>. Without a file it uses the defaults. Flags win
        over the file, and the file wins over defaults.
      </p>
      <pre>
        <span className={styles.comment}># grove settings. Delete a line to use its default.</span>
        {'\n\n'}
        <span className={styles.comment}>
          # Color theme. "grove themes" lists them. The --theme flag overrides it.
        </span>
        {'\ntheme = "branch"\n\n'}
        <span className={styles.comment}># Picker key bindings. Allowed: "default", "vim".</span>
        {'\nkeymap = "default"\n\n'}
        <span className={styles.comment}>
          # Show sessions whose directory is gone. The --all flag overrides it.
        </span>
        {'\nshow_gone = false\n\n'}
        <span className={styles.comment}># Group the picker by project. Toggle with ctrl+g.</span>
        {'\ngroup_by_repo = false'}
      </pre>
      <p>
        Saving from the settings popup rewrites only the changed lines, keeps your comments, and
        creates the file if needed. An unknown key or invalid value exits with code 2 and names the
        key and its allowed values.
      </p>

      <h2 id="themes">Themes</h2>
      <p>
        {themes.length} built-in themes. Set <code>theme</code> in the config or pass{' '}
        <code>--theme NAME</code>; <code>grove themes</code> prints each with a color sample. Every
        theme keeps text, muted, accent and match at 4.5:1 contrast or more.
      </p>
      <ul className={styles.chips}>
        {themes.map((t) => (
          <li key={t}>
            <code>{t}</code>
          </li>
        ))}
      </ul>

      <h3 id="custom-themes">Custom themes</h3>
      <pre>
        {'theme = "midnight"\n\n[themes.midnight]\nbase = "nord"        '}
        <span className={styles.comment}># built-in to inherit from, default "branch"</span>
        {'\naccent = "#FF8800"\nselection = "#2B3A55"'}
      </pre>
      <p>
        Roles, each a <code>#RRGGBB</code> color:
      </p>
      <ul className={styles.chips}>
        {themeRoles.map((r) => (
          <li key={r}>
            <code>{r}</code>
          </li>
        ))}
      </ul>
      <p>A custom theme named like a built-in replaces it, with a warning on stderr.</p>
    </>
  );
}
