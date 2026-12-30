// The Store screen: this account's key-value store. Every key is listed on the
// left; the one that is open is on the right, ready to read, copy or change.
//
// The page uses the JSON routes under /api/store. curl uses /api/kv/{key},
// which takes and gives the raw text; the "Use" screen shows how,
// with this server's address filled in. Both reach the same values. An
// instance admin can give the curl door a short address, /<slug>/{key} or
// /{key}, on that screen; its examples then use that one.
const Store = {
  me: null,
  limit: 0,
  // True for an account that may only read.
  readOnly: false,
  // What the right-hand pane shows: "none", "new" (a key being made) or "key".
  mode: "none",
  // The stored value on show, or null: { key , value , text , revision }. text
  // is value as the box gives it back, which has other line ends if value has
  // Windows ones, so unsaved typing is told from that.
  loaded: null,
  // Goes up each time the pane shows something else, so a late answer for what
  // it showed before is dropped.
  turn: 0,
  // Per key, the writes made on this page: see record().
  chains: {},
  // The key whose history is open, or null.
  historyKey: null,
  // The addresses on the Lists card, by the end of their element's id.
  listQueries: {
    top: "push=top",
    end: "push=end",
    max: "push=top&max=100",
    first: "index=0",
    last: "index=-1",
  },

  async init( me ) {
    this.me = me;
    // Off in config.yaml, the routes answer 404, so there is nothing to show.
    if ( me.kv_enabled === false ) return;
    this.limit = me.kv_max_value_bytes || 0;
    Dom.show( Dom.get( "store-panel" ) , true );
    // A view link has no API keys, so nothing on that screen is for it.
    Dom.show( Dom.get( "curl-panel" ) , !me.viewing );
    // The store is what this app is for, so it is where a sign-in lands.
    Nav.fallback = "store";

    Dom.get( "store-curl-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "store-curl" ) ) );
    Dom.get( "store-ios-url-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "store-ios-url" ) ) );
    Dom.get( "store-ios-header-name-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "store-ios-header-name" ) ) );
    Dom.get( "store-ios-header-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "store-ios-header" ) ) );
    Dom.show( Dom.get( "store-ios-key-create" ) , me.api_keys_enabled !== false );
    Dom.get( "store-ios-key-create" ).addEventListener( "click" , () => this.createIosKey() );
    Dom.get( "store-ios-key-forget" ).addEventListener( "click" , () => this.showIosKey( "" ) );
    this.showIosKey( "" );
    for ( const name of Object.keys( this.listQueries ) ) {
      Dom.get( "store-list-" + name + "-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "store-list-" + name ) ) );
    }
    Dom.text( Dom.get( "store-list-note" ) , I18n.get( "store.lists_note" ).replace( "{limit}" , () => Dom.size( this.limit ) ) );
    this.showCurl( "/api/kv/" );
    await this.initAddress();

    this.readOnly = me.role === "viewer" || Boolean( me.viewing );
    Dom.get( "store-value" ).readOnly = this.readOnly;
    Dom.text( Dom.get( "store-pick" ) , I18n.get( this.readOnly ? "store.pick_view_only" : "store.pick" ) );
    Dom.show( Dom.get( "store-alert" ) , me.alerts_enabled !== false );

    const form = Dom.get( "store-form" );
    Dom.onSubmit( form , this.onSave.bind( this ) );
    form.addEventListener( "input" , () => this.showSize() );
    form.addEventListener( "keydown" , ( event ) => this.onKey( event ) );
    Dom.onPress( Dom.get( "store-new" ) , () => this.startNew() );
    Dom.get( "store-back" ).addEventListener( "click" , () => this.back() );
    Dom.onPress( Dom.get( "store-copy" ) , () => this.copy() );
    Dom.onPress( Dom.get( "store-history" ) , () => this.toggleHistory() );
    Dom.get( "store-alert" ).addEventListener( "click" , () => Alerts.startFor( this.loaded.key ) );
    Dom.onPress( Dom.get( "store-delete" ) , () => this.remove() );
    Dom.get( "store-conflict-load" ).addEventListener( "click" , () => this.load( this.formKey() ) );
    Dom.onPress( Dom.get( "store-conflict-overwrite" ) , () => this.save( true ) );
    Dom.get( "store-history-close" ).addEventListener( "click" , () => this.closeHistory() );
    Fresh.holdWhile( () => this.dirty() );
    this.close();

    Pager.sortable( "store-table" , () => this.refresh() );
    Pager.search( "store-table" , "store-search" , () => this.refresh() );
    await this.refresh();
  },

  // The curl examples and the iOS and list addresses, with base the path values are
  // reached at.
  showCurl( base ) {
    const origin = window.location.origin;
    Dom.text( Dom.get( "store-curl" ) , I18n.get( "store.curl_example" )
      .split( "{base}" ).join( origin + base )
      .split( "{url}" ).join( origin ) );
    Dom.text( Dom.get( "store-ios-url" ) , origin + base + "greeting" );
    for ( const [ name , query ] of Object.entries( this.listQueries ) ) {
      Dom.text( Dom.get( "store-list-" + name ) , origin + base + "mylist?" + query );
    }
  },

  // The iOS card's header value, with key in it, or a placeholder for "". A
  // key made here is held only in the page, as on the MCP card.
  showIosKey( key ) {
    Dom.text( Dom.get( "store-ios-header" ) , "Bearer " + ( key || I18n.get( "store.ios_placeholder_key" ) ) );
    Dom.show( Dom.get( "store-ios-key-notice" ) , key !== "" );
  },

  // Make a key and copy the header value with it. Safari only lets a click
  // copy something not ready yet as a ClipboardItem holding a promise, so the
  // copy starts before the key is back. Where that fails the value is still on
  // the page, with its own Copy button.
  async createIosKey() {
    const button = Dom.get( "store-ios-key-create" );
    const name = I18n.get( "store.ios_key_name" );
    button.disabled = true;
    try {
      const creating = Api.createKey( name , "user" , null );
      let copying = null;
      if ( navigator.clipboard && window.ClipboardItem ) {
        const value = creating.then( ( created ) => new Blob( [ "Bearer " + created.credential ] , { type: "text/plain" } ) );
        try {
          copying = navigator.clipboard.write( [ new ClipboardItem( { "text/plain": value } ) ] ).then( () => true , () => false );
        } catch ( error ) {
          value.catch( () => {} );
        }
      }
      const created = await creating;
      this.showIosKey( created.credential );
      Dom.text( Dom.get( "store-ios-key-notice-text" ) , I18n.get( "store.ios_key_notice" ).replace( "{name}" , () => name ) );
      if ( copying && await copying ) Dom.toast( I18n.get( "ui.copied" ) , "ok" );
      else await Dom.copy( Dom.get( "store-ios-header" ) );
      await Keys.refreshBoth();
    } catch ( error ) {
      App.showError( error.message );
    } finally {
      button.disabled = false;
    }
  },

  // The short address: everyone sees it in the curl card; an admin edits it.
  async initAddress() {
    let address;
    try {
      address = await Api.storeAddress();
    } catch ( error ) {
      return;
    }
    this.showCurl( address.base );
    if ( !App.inInstanceAdmin() ) return;
    Dom.show( Dom.get( "store-address-card" ) , true );
    this.fillAddress( address );
    Dom.get( "store-address-enabled" ).addEventListener( "change" , () => this.showAddressPreview() );
    Dom.get( "store-address-slug" ).addEventListener( "input" , () => this.showAddressPreview() );
    Dom.get( "store-address-generate" ).addEventListener( "click" , () => this.saveAddress( true ) );
    Dom.onSubmit( Dom.get( "store-address-form" ) , ( event ) => { event.preventDefault(); this.saveAddress( false ); } );
  },

  fillAddress( address ) {
    Dom.get( "store-address-enabled" ).checked = address.enabled;
    Dom.get( "store-address-slug" ).value = address.slug;
    this.showAddressPreview();
  },

  showAddressPreview() {
    const enabled = Dom.get( "store-address-enabled" ).checked;
    const slug = Dom.get( "store-address-slug" ).value.trim();
    const base = !enabled ? "/api/kv/" : ( slug === "" ? "/" : "/" + slug + "/" );
    Dom.text( Dom.get( "store-address-preview" ) , window.location.origin + base + "<key>" );
  },

  // generate: ask the server for a random slug of the chosen length.
  async saveAddress( generate ) {
    const body = { enabled: Dom.get( "store-address-enabled" ).checked };
    if ( generate ) {
      body.enabled = true;
      body.generate = Number( Dom.get( "store-address-length" ).value ) || 8;
    } else {
      body.slug = Dom.get( "store-address-slug" ).value.trim();
    }
    try {
      const saved = await Api.setStoreAddress( body );
      this.fillAddress( saved );
      this.showCurl( saved.base );
      Dom.toast( I18n.get( "store.address_saved" ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  bytes( text ) {
    return new TextEncoder().encode( text ).length;
  },

  // The size under the box, and whether there is anything to save.
  showSize() {
    const size = this.bytes( Dom.get( "store-value" ).value );
    const info = Dom.get( "store-value-info" );
    Dom.text( info , I18n.get( "store.value_info" )
      .replace( "{size}" , Dom.size( size ) )
      .replace( "{limit}" , Dom.size( this.limit ) ) );
    info.classList.toggle( "text-danger" , this.limit > 0 && size > this.limit );
    Dom.get( "store-save" ).disabled = !this.dirty();
  },

  // The key a save would write.
  formKey() {
    return this.mode === "key" ? this.loaded.key : Dom.get( "store-key" ).value.trim();
  },

  dirty() {
    const typed = Dom.get( "store-value" ).value;
    if ( this.mode === "key" ) return typed !== this.loaded.text;
    return this.mode === "new" && ( typed !== "" || Dom.get( "store-key" ).value.trim() !== "" );
  },

  // Asks before unsaved typing is dropped. True: go on.
  async leave() {
    return !this.dirty() || await Dom.confirm( I18n.get( "store.unsaved" ) );
  },

  // Puts the pane in a mode. Below lg only one side shows at a time: the pane
  // while a key is open or being made, else the list.
  setMode( mode , loaded ) {
    this.turn += 1;
    this.mode = mode;
    this.loaded = loaded;
    this.showConflict( null );
    this.closeHistory();
    this.paint();
  },

  paint() {
    const open = this.mode !== "none";
    const stored = this.mode === "key";
    for ( const [ id , away ] of [ [ "store-list-pane" , open ] , [ "store-value-pane" , !open ] ] ) {
      Dom.get( id ).classList.toggle( "d-none" , away );
      Dom.get( id ).classList.toggle( "d-lg-block" , away );
    }
    Dom.show( Dom.get( "store-pick" ) , !open );
    Dom.show( Dom.get( "store-open" ) , open );
    Dom.show( Dom.get( "store-key-field" ) , !stored );
    // A hidden field that is required would stop the form without a word.
    Dom.get( "store-key" ).disabled = stored;
    // Not Dom.show: .d-flex would win over the hidden attribute.
    Dom.get( "store-key-actions" ).classList.toggle( "d-none" , !stored );
    const heading = Dom.get( "store-open-heading" );
    Dom.text( heading , stored ? this.loaded.key : I18n.get( "store.new_heading" ) );
    heading.classList.toggle( "font-monospace" , stored );
    this.paintInfo();
    this.showSize();
    this.markRows();
  },

  // When and from where the open value was set.
  paintInfo() {
    const info = Dom.get( "store-open-info" );
    Dom.show( info , this.mode === "key" );
    if ( this.mode !== "key" ) return;
    info.replaceChildren( I18n.get( "store.table_updated" ) + " " , Dom.when( this.loaded.updated_at ) );
    if ( this.loaded.updated_by ) info.append( " \u00b7 " + I18n.get( "store.history_by" ) + " " + this.loaded.updated_by );
  },

  // Marks the open key in the list.
  markRows() {
    Dom.get( "store-table" ).querySelectorAll( "tbody tr" ).forEach( ( row ) => {
      if ( this.mode === "key" && row.getAttribute( "data-key" ) === this.loaded.key ) row.setAttribute( "aria-current" , "true" );
      else row.removeAttribute( "aria-current" );
    } );
  },

  // Nothing open.
  close() {
    Dom.get( "store-key" ).value = "";
    Dom.get( "store-value" ).value = "";
    this.setMode( "none" , null );
  },

  async back() {
    const key = this.mode === "key" ? this.loaded.key : null;
    if ( !await this.leave() ) return;
    this.close();
    const row = this.rowOf( key );
    if ( !row ) return;
    Dom.reveal( row , "center" );
    row.querySelector( "button" ).focus( { preventScroll: true } );
  },

  async startNew() {
    if ( !await this.leave() ) return;
    this.blank();
    Dom.reveal( Dom.get( "store-value-pane" ) );
    Dom.get( "store-key" ).focus( { preventScroll: true } );
  },

  blank() {
    this.close();
    this.setMode( "new" , null );
  },

  // Shows a stored value, as storeGet answers it.
  fill( found ) {
    const box = Dom.get( "store-value" );
    box.value = found.value;
    box.scrollTop = 0;
    this.setMode( "key" , { ...found , text: box.value } );
  },

  // Opens a key from the list.
  async open( key ) {
    if ( this.mode === "key" && this.loaded.key === key && this.dirty() ) return;
    if ( !await this.leave() ) return;
    if ( !await this.load( key ) ) return;
    const heading = Dom.get( "store-open-heading" );
    Dom.movedOnPurpose();
    window.scrollTo( { top: Math.min( window.scrollY , this.paneTop() ) , behavior: "instant" } );
    heading.focus( { preventScroll: true } );
  },

  // Where the page scrolls to for the pane to start under the navbar.
  paneTop() {
    const pane = Dom.get( "store-value-pane" );
    const gap = parseFloat( window.getComputedStyle( pane.querySelector( ".card" ) ).scrollMarginTop ) || 0;
    return Math.max( 0 , pane.getBoundingClientRect().top + window.scrollY - gap );
  },

  // Puts what is stored under key now in the pane, in place of whatever is
  // there. False if it could not, or something else was opened meanwhile.
  async load( key ) {
    const turn = this.turn += 1;
    let now;
    try {
      now = await this.current( key );
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    if ( turn !== this.turn ) return false;
    if ( now.revision === 0 ) {
      this.close();
      App.showError( I18n.get( "store.gone" ).replace( "{key}" , () => key ) );
      await this.refresh();
      return false;
    }
    this.fill( now );
    return true;
  },

  // Copies the value: as it is stored, or as typed if it was changed.
  async copy() {
    const box = Dom.get( "store-value" );
    const value = this.mode === "key" && !this.dirty() ? this.loaded.value : box.value;
    try {
      await navigator.clipboard.writeText( value );
      Dom.toast( I18n.get( "ui.copied" ) , "ok" );
    } catch ( error ) {
      box.focus();
      box.select();
      Dom.toast( I18n.get( "ui.copy_hint" ) , "ok" );
    }
  },

  // Ctrl+S or Cmd+S saves.
  onKey( event ) {
    if ( event.key.toLowerCase() !== "s" || !( event.metaKey || event.ctrlKey ) || event.shiftKey || event.altKey ) return;
    event.preventDefault();
    const save = Dom.get( "store-save" );
    if ( !this.readOnly && !save.disabled ) Dom.get( "store-form" ).requestSubmit( save );
  },

  // What is stored under key now: no value and revision 0 when there is none.
  async current( key ) {
    try {
      return await Api.storeGet( key );
    } catch ( error ) {
      if ( error.status === 404 ) return { key: key , value: null , revision: 0 };
      throw error;
    }
  },

  async onSave( event ) {
    event.preventDefault();
    await this.save( false );
  },

  // Saves what is in the form. If the value is no longer the one that was
  // opened, or a new key turns out to be taken, nothing is saved and the person
  // is asked what to do, unless overwrite says they already chose.
  async save( overwrite ) {
    const key = this.formKey();
    const value = Dom.get( "store-value" ).value;
    const opened = this.mode === "key" ? this.loaded.revision : 0;
    const turn = this.turn;
    try {
      const before = await this.current( key );
      if ( !overwrite && before.revision !== opened ) {
        if ( turn === this.turn ) this.showConflict( key );
        return;
      }
      const saved = await Api.storeSet( key , value , before.revision );
      this.record( before , value , saved.revision , I18n.get( "undo.set_value" ) );
      Dom.toast( I18n.get( "store.saved" ).replace( "{key}" , () => key ) , "ok" );
      // Another key may have been opened while this saved. If not, the box is
      // left as it is: more may have been typed in it.
      if ( turn === this.turn ) {
        this.mode = "key";
        this.loaded = { ...saved , key: key , value: value , text: value };
        this.showConflict( null );
        this.paint();
        if ( !this.dirty() ) Undo.saved( Dom.get( "store-form" ) );
      }
      await this.refreshAll( key );
      if ( before.revision === 0 && turn === this.turn ) this.scrollToRow( key );
    } catch ( error ) {
      // Written by someone else between the read above and the save.
      if ( error.status === 409 && error.payload && error.payload.revision !== undefined ) {
        if ( turn === this.turn ) this.showConflict( key );
      } else App.showError( error.message );
    }
  },

  // A write is one undo step: back to the value before it, or to no value at
  // all when the key is new.
  //
  // Writes made here on top of one another share a chain, which knows the
  // revision the last of them (or of their undos) left. Undo writes only if
  // the value is still there, and Undo answers the 409 otherwise. A write on
  // top of someone else's starts a new chain, so undoing past it stops rather
  // than taking their change away.
  record( before , value , revision , label ) {
    const key = before.key;
    let chain = this.chains[ key ];
    if ( !chain || chain.revision !== before.revision ) {
      chain = { revision: 0 };
      this.chains[ key ] = chain;
    }
    chain.revision = revision;
    const put = async ( text ) => {
      if ( text === null ) {
        const now = await this.current( key );
        if ( now.revision !== chain.revision ) throw Object.assign( new Error( I18n.get( "undo.conflict" ) ) , { status: 409 } );
        await Api.storeDelete( key );
        chain.revision = 0;
      } else {
        chain.revision = ( await Api.storeSet( key , text , chain.revision ) ).revision;
      }
      await this.reload( key );
    };
    Undo.record( { label: label , undo: () => put( before.value ) , redo: () => put( value ) } );
  },

  // After the value changed some other way (undo, a restored version): the
  // list, the history, and the pane if it shows that key or nothing. Text being
  // typed is kept, and saving it asks first.
  async reload( key ) {
    const turn = this.turn;
    if ( !this.dirty() && ( this.mode !== "key" || this.loaded.key === key ) ) {
      const now = await this.current( key );
      if ( turn === this.turn && !this.dirty() ) {
        const history = this.historyKey;
        if ( now.revision === 0 ) this.close();
        else this.fill( now );
        if ( now.revision !== 0 && history === key ) this.historyKey = key;
      }
    }
    await this.refreshAll( key );
  },

  async refreshAll( key ) {
    await this.refresh();
    if ( this.historyKey === key ) await this.drawHistory();
  },

  // The notice that nothing was saved, and why, or none for null.
  showConflict( key ) {
    Dom.show( Dom.get( "store-conflict" ) , key !== null );
    if ( key === null ) return;
    const words = this.mode === "new" ? "store.exists" : "store.conflict";
    Dom.text( Dom.get( "store-conflict-text" ) , I18n.get( words ).replace( "{key}" , () => key ) );
    Dom.text( Dom.get( "store-conflict-load" ) , I18n.get( words + "_load" ) );
    Dom.reveal( Dom.get( "store-conflict" ) );
  },

  // The open key's earlier values, to look at and restore.
  async toggleHistory() {
    if ( this.historyKey ) {
      this.closeHistory();
      return;
    }
    this.historyKey = this.loaded.key;
    await this.drawHistory();
    if ( this.historyKey ) Dom.reveal( Dom.get( "store-history-card" ) );
  },

  closeHistory() {
    this.historyKey = null;
    Dom.show( Dom.get( "store-history-card" ) , false );
    Dom.get( "store-history" ).setAttribute( "aria-expanded" , "false" );
  },

  async drawHistory() {
    const key = this.historyKey;
    let page;
    try {
      page = await Api.storeHistory( key );
    } catch ( error ) {
      this.closeHistory();
      // Deleted: there is no history to show, and nothing went wrong.
      if ( error.status !== 404 ) App.showError( error.message );
      return;
    }
    if ( this.historyKey !== key ) return;
    Dom.get( "store-history-table" ).querySelector( "tbody" ).replaceChildren( ...page.versions.map( ( version ) => this.versionRow( key , version ) ) );
    Dom.show( Dom.get( "store-history-list" ) , page.versions.length > 0 );
    Dom.show( Dom.get( "store-history-empty" ) , page.versions.length === 0 );
    Dom.show( Dom.get( "store-version" ) , false );
    Dom.show( Dom.get( "store-history-card" ) , true );
    Dom.get( "store-history" ).setAttribute( "aria-expanded" , "true" );
  },

  versionRow( key , version ) {
    const button = ( label , run , write ) => Dom.el( "button" , {
      class: "btn btn-sm btn-outline-secondary",
      attrs: write ? { type: "button" , "data-write": "" } : { type: "button" },
      text: I18n.get( label ),
      on: { click: run },
    } );
    return Dom.el( "tr" , { children: [
      Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.when( version.updated_at ) ] } ),
      Dom.el( "td" , { class: "text-nowrap" , text: Dom.size( version.size ) } ),
      Dom.el( "td" , { class: "text-break" , text: version.updated_by || "" } ),
      Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.rowActions( key , [
        button( "store.history_view" , () => this.viewVersion( key , version ) , false ),
        button( "store.history_restore" , () => this.restoreVersion( key , version ) , true ),
      ] ) ] } ),
    ] } );
  },

  async viewVersion( key , version ) {
    try {
      const found = await Api.storeVersion( key , version.revision );
      if ( this.historyKey !== key ) return;
      Dom.text( Dom.get( "store-version-heading" ) , I18n.get( "store.history_version" )
        .replace( "{when}" , () => new Date( found.updated_at ).toLocaleString() ) );
      Dom.text( Dom.get( "store-version-value" ) , found.value );
      Dom.show( Dom.get( "store-version" ) , true );
      Dom.reveal( Dom.get( "store-version" ) );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  async restoreVersion( key , version ) {
    try {
      const before = await this.current( key );
      const restored = await Api.storeRestoreVersion( key , version.revision , before.revision );
      this.record( before , restored.value , restored.revision , I18n.get( "undo.restored_version" ) );
      Dom.toast( I18n.get( "store.history_restored" ).replace( "{key}" , () => key ) , "ok" );
      await this.reload( key );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  async remove() {
    const key = this.loaded.key;
    if ( !await this.leave() ) return;
    const drop = async () => {
      await Api.storeDelete( key );
      if ( this.mode === "key" && this.loaded.key === key ) this.close();
      await this.refresh();
    };
    try {
      await drop();
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Undo.record( {
      label: I18n.get( "undo.deleted_value" ),
      toast: true,
      undo: async () => { await Api.storeRestore( key ); await this.reload( key ); },
      redo: drop,
    } );
  },

  rowOf( key ) {
    return Array.from( Dom.get( "store-table" ).querySelectorAll( "tbody tr" ) ).find( ( row ) => key !== null && row.getAttribute( "data-key" ) === key );
  },

  // Scrolls the list, not the page, to a key just made.
  scrollToRow( key ) {
    const row = this.rowOf( key );
    if ( !row ) return;
    const list = row.closest( ".store-keys" );
    const top = row.offsetTop - list.clientHeight / 2;
    if ( row.offsetTop < list.scrollTop || row.offsetTop + row.offsetHeight > list.scrollTop + list.clientHeight ) list.scrollTop = top;
  },

  // A press anywhere on a row opens its key; the button is what the keyboard
  // and a screen reader use, and its press reaches the row too.
  renderRow( row ) {
    Dom.get( "store-table" ).querySelector( "tbody" ).appendChild( Dom.el( "tr" , {
      attrs: { "data-key": row.key },
      on: { click: () => this.open( row.key ) },
      children: [
        Dom.el( "td" , { children: [ Dom.el( "button" , { class: "store-key font-monospace" , attrs: { type: "button" } , text: row.key } ) ] } ),
        Dom.el( "td" , { class: "text-nowrap d-lg-none d-xl-table-cell" , text: Dom.size( row.size ) } ),
        Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.when( row.updated_at ) ] } ),
      ],
    } ) );
  },

  async refresh() {
    // As many as the server gives at once, so the list is nearly always whole.
    const params = { ...Pager.params( "store-table" ) , limit: 1000 };
    const page = await Pager.load( "store-table" , "values" , ( offset ) => Api.storeList( offset , params ) , this.renderRow.bind( this ) );
    if ( !page ) return;
    this.markRows();
    const none = page.total === 0 && !Pager.narrowed( "store-table" );
    Dom.show( Dom.get( "store-empty" ) , none );
    // Nothing to pick from, so the first key's form is there already.
    if ( none && this.mode === "none" && !this.readOnly ) this.blank();
  },
};
