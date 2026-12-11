// The Store screen: this account's key-value store.
//
// The page uses the JSON routes under /api/store. curl uses /api/kv/{key},
// which takes and gives the raw text; the curl card shows how, with this
// server's address filled in. Both reach the same values. An instance admin
// can give the curl door a short address, /<slug>/{key} or /{key} (the last
// card); the curl card then shows that one.
const Store = {
  me: null,
  limit: 0,

  async init( me ) {
    this.me = me;
    // Off in config.yaml, the routes answer 404, so there is nothing to show.
    if ( me.kv_enabled === false ) return;
    this.limit = me.kv_max_value_bytes || 0;
    Dom.show( Dom.get( "store-panel" ) , true );
    // The store is what this app is for, so it is where a sign-in lands.
    Nav.fallback = "store";

    Dom.get( "store-curl-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "store-curl" ) ) );
    this.showCurl( "/api/kv/" );
    await this.initAddress();

    const form = Dom.get( "store-form" );
    Dom.onSubmit( form , this.onSave.bind( this ) );
    Dom.get( "store-new" ).addEventListener( "click" , () => this.fill( "" , "" ) );
    Dom.get( "store-value" ).addEventListener( "input" , () => this.showSize() );
    this.showSize();

    Pager.sortable( "store-table" , () => this.refresh() );
    Pager.search( "store-table" , "store-search" , () => this.refresh() );
    await this.refresh();
  },

  // The curl examples, with base the path values are reached at.
  showCurl( base ) {
    const origin = window.location.origin;
    Dom.text( Dom.get( "store-curl" ) , I18n.get( "store.curl_example" )
      .split( "{base}" ).join( origin + base )
      .split( "{url}" ).join( origin ) );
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

  showSize() {
    const size = this.bytes( Dom.get( "store-value" ).value );
    const info = Dom.get( "store-value-info" );
    Dom.text( info , I18n.get( "store.value_info" )
      .replace( "{size}" , Dom.size( size ) )
      .replace( "{limit}" , Dom.size( this.limit ) ) );
    info.classList.toggle( "text-danger" , this.limit > 0 && size > this.limit );
  },

  fill( key , value ) {
    Dom.get( "store-key" ).value = key;
    Dom.get( "store-value" ).value = value;
    this.showSize();
  },

  // What is stored under key now, or null: what an undo puts back.
  async current( key ) {
    try {
      return ( await Api.storeGet( key ) ).value;
    } catch ( error ) {
      if ( error.status === 404 ) return null;
      throw error;
    }
  },

  // Saving is one undo step: back to the value it had, or to no value at all
  // when the key is new.
  async onSave( event ) {
    event.preventDefault();
    const form = event.target;
    const key = Dom.get( "store-key" ).value.trim();
    const value = Dom.get( "store-value" ).value;
    try {
      const previous = await this.current( key );
      await Api.storeSet( key , value );
      Undo.record( {
        label: I18n.get( "undo.set_value" ),
        undo: async () => {
          if ( previous === null ) await Api.storeDelete( key );
          else await Api.storeSet( key , previous );
          await this.reload( key );
        },
        redo: async () => { await Api.storeSet( key , value ); await this.reload( key ); },
      } );
      Undo.saved( form );
      Dom.toast( I18n.get( "store.saved" ).replace( "{key}" , key ) , "ok" );
      await this.refresh();
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  // After an undo or redo: the list, and the form if it shows that key.
  async reload( key ) {
    if ( Dom.get( "store-key" ).value.trim() === key ) {
      const value = await this.current( key );
      this.fill( key , value === null ? "" : value );
    }
    await this.refresh();
  },

  async edit( row ) {
    try {
      const found = await Api.storeGet( row.key );
      this.fill( found.key , found.value );
      Dom.reveal( Dom.get( "store-edit-card" ) );
      Dom.get( "store-value" ).focus( { preventScroll: true } );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  async remove( row ) {
    try {
      await Api.storeDelete( row.key );
      await this.refresh();
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Undo.record( {
      label: I18n.get( "undo.deleted_value" ),
      toast: true,
      undo: async () => { await Api.storeRestore( row.key ); await this.refresh(); },
      redo: async () => { await Api.storeDelete( row.key ); await this.refresh(); },
    } );
  },

  renderRow( row ) {
    const cells = [
      Dom.el( "td" , { class: "text-break font-monospace" , text: row.key } ),
      Dom.el( "td" , { class: "text-nowrap" , text: Dom.size( row.size ) } ),
      Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.when( row.updated_at ) ] } ),
      Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.rowActions( row.key , [
        Dom.el( "button" , {
          class: "btn btn-sm btn-outline-secondary",
          attrs: { type: "button" , "data-write": "" },
          text: I18n.get( "store.edit_button" ),
          on: { click: () => this.edit( row ) },
        } ),
        Dom.el( "button" , {
          class: "btn btn-sm btn-outline-danger",
          attrs: { type: "button" , "data-write": "" },
          text: I18n.get( "store.delete_button" ),
          on: { click: () => this.remove( row ) },
        } ),
      ] ) ] } ),
    ];
    Dom.get( "store-table" ).querySelector( "tbody" ).appendChild( Dom.el( "tr" , { children: cells } ) );
  },

  async refresh() {
    const params = Pager.params( "store-table" );
    const page = await Pager.load( "store-table" , "values" , ( offset ) => Api.storeList( offset , params ) , this.renderRow.bind( this ) );
    if ( page ) Dom.show( Dom.get( "store-empty" ) , page.total === 0 && !Pager.narrowed( "store-table" ) );
  },
};
