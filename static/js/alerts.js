// The Alerts screen: watches on keys of this account's store, the alerts they
// sent, and where those go (Pushover and iPB). app.js calls Alerts.init( me );
// with alerts switched off in config.yaml the routes answer 404, so it stops
// at the first line.
//
// Watch names, keys, condition text and error text are other people's text, so
// every one goes through textContent. See the note at the top of dom.js.
//
// The server holds the rules for a watch (server/models/watch.go); the form
// only keeps the choices that cannot work together from being offered, and the
// server's own message is shown for anything else it refuses.
const Alerts = {
  me: null,
  // In the order the server lists them, which is the order they are shown in.
  events: [ "start" , "stop" , "create" , "change" , "write" , "delete" , "quiet" ],
  channels: [ "pushover" , "ipb" ],
  ops: [ "equals" , "contains" , "starts_with" , "ends_with" , "matches" , "gt" , "gte" , "lt" , "lte" , "between" , "exists" ],
  numericOps: [ "gt" , "gte" , "lt" , "lte" , "between" ],
  // The watch the form edits, or null while it makes a new one.
  editing: null,
  // A new watch picks its own events (change, or start once there are
  // conditions) until the person ticks one themselves.
  autoOn: true,
  // The condition rows now in the form: { node , field , op , value , high , not , valueCol , highCol }.
  rows: [],
  rowCount: 0,
  // The fields of the two key cards, built once: { name , flag , input , state , remove }.
  keyFields: [],
  serverFields: [],
  // The iPB address as the server has it, to tell whether it was changed.
  loadedUrl: "",

  async init( me ) {
    if ( me.alerts_enabled === false ) return;
    this.me = me;
    Dom.show( Dom.get( "alerts-panel" ) , true );

    this.renderEvents();
    Dom.onSubmit( Dom.get( "watch-form" ) , this.onSave.bind( this ) );
    Dom.get( "watch-new" ).addEventListener( "click" , () => this.openNew( {} ) );
    Dom.get( "watch-cancel" ).addEventListener( "click" , () => this.closeForm() );
    Dom.get( "watch-add-condition" ).addEventListener( "click" , () => this.addCondition( null , true ) );
    [ "watch-prefix" , "watch-added-only" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.sync() ) );

    Pager.sortable( "watches-table" , () => this.refresh() );
    Pager.search( "watches-table" , "watches-search" , () => this.refresh() );
    // Only the tables: an open form is never redrawn under the person typing in it.
    Changes.watch( "alerts" , { screen: "alerts" , refresh: () => this.refreshAll() } );

    // Where alerts go is a browser session's alone, and a viewer changes nothing.
    const signedIn = !me.viewing && me.role !== "viewer";
    if ( signedIn ) this.initKeys();
    if ( signedIn && me.is_owner ) this.initServer();
    await this.refreshAll();
  },

  // Another screen's way in: Store's "Alert me" opens a new watch on its key.
  startFor( key ) {
    Nav.show( "alerts" );
    this.openNew( { key: key , name: key.slice( 0 , 80 ) } );
  },

  // ---------------------------------------------------------------------------
  // The watches
  // ---------------------------------------------------------------------------

  button( key , tone , onClick ) {
    return Dom.el( "button" , {
      class: "btn btn-sm btn-outline-" + tone,
      attrs: { type: "button" },
      text: I18n.get( key ),
      on: { click: onClick },
    } );
  },

  // "{name}" in a language.yaml line filled in one pass, so a value that
  // itself holds braces is left as it is.
  say( key , values ) {
    return I18n.get( key ).replace( /\{(\w+)\}/g , ( whole , name ) => ( name in values ? String( values[ name ] ) : whole ) );
  },

  // The parts of a watch a person sets, in one fixed shape: sent to the server,
  // used as what a watch is expected to be, and compared to see if anything
  // changed.
  shape( raw ) {
    const inOrder = ( list , known ) => known.filter( ( each ) => ( list || [] ).includes( each ) );
    return {
      name: ( raw.name || "" ).trim(),
      key: raw.key || "",
      prefix: Boolean( raw.prefix ),
      conditions: ( raw.conditions || [] ).map( ( condition ) => ( {
        field: condition.field || "",
        op: condition.op,
        value: condition.value || "",
        high: condition.high || "",
        not: Boolean( condition.not ),
      } ) ),
      any: Boolean( raw.any ),
      added_only: Boolean( raw.added_only ),
      on: inOrder( raw.on , this.events ),
      quiet_minutes: raw.quiet_minutes || 0,
      channels: inOrder( raw.channels , this.channels ),
      urgency: raw.urgency || "normal",
      hide_value: Boolean( raw.hide_value ),
      cooldown_minutes: raw.cooldown_minutes || 0,
    };
  },

  conditionText( condition ) {
    const subject = condition.field || I18n.get( "alerts.sum_value" );
    let text;
    if ( condition.op === "exists" ) text = this.say( "alerts.sum_exists" , { subject: subject } );
    else if ( condition.op === "between" ) text = this.say( "alerts.sum_between" , { subject: subject , low: condition.value , high: condition.high } );
    else text = this.say( "alerts.sum_condition" , { subject: subject , op: I18n.get( "alerts.sum_" + condition.op ) , value: condition.value } );
    return condition.not ? this.say( "alerts.sum_not" , { condition: text } ) : text;
  },

  // "starts matching: value > 80", "changes", "quiet for 60 min".
  summary( watch ) {
    const conditions = ( watch.conditions || [] ).map( ( condition ) => this.conditionText( condition ) )
      .join( I18n.get( watch.any ? "alerts.sum_or" : "alerts.sum_and" ) );
    return this.events.filter( ( event ) => ( watch.on || [] ).includes( event ) ).map( ( event ) => {
      const text = this.say( "alerts.sum_" + event , { conditions: conditions , minutes: watch.quiet_minutes } );
      // The conditions filter these three; the others do not look at them.
      if ( conditions !== "" && [ "create" , "change" , "write" ].includes( event ) ) {
        return this.say( "alerts.sum_filtered" , { what: text , conditions: conditions } );
      }
      return text;
    } ).join( I18n.get( "alerts.sum_join" ) );
  },

  async refreshAll() {
    await Promise.all( [ this.refresh() , this.refreshAlerts() ] );
  },

  async refresh() {
    const body = Dom.get( "watches-table" ).querySelector( "tbody" );
    await Pager.load( "watches-table" , "watches" , ( offset ) => Api.watches( offset , Pager.params( "watches-table" ) ) , ( watch ) => {
      const edit = this.button( "alerts.edit_button" , "secondary" , () => this.openEdit( watch ) );
      const test = this.button( "alerts.test_button" , "secondary" , async () => {
        try {
          await Api.testWatch( watch.id );
          Dom.toast( I18n.get( "alerts.test_sent" ) , "ok" );
          await this.refreshAlerts();
        } catch ( error ) { App.showError( error.message ); }
      } );
      const toggle = this.button( watch.enabled ? "alerts.disable_button" : "alerts.enable_button" , "secondary" , async () => {
        try {
          await Api.setWatchOn( watch.id , !watch.enabled );
          await this.refresh();
        } catch ( error ) { App.showError( error.message ); }
      } );
      // Delete asks nothing and offers Undo, like a webhook.
      const remove = this.button( "alerts.delete_button" , "danger" , async () => {
        try {
          await Api.deleteWatch( watch.id );
          if ( this.editing && this.editing.id === watch.id ) this.closeForm();
          await this.refresh();
        } catch ( error ) {
          App.showError( error.message );
          return;
        }
        Undo.record( {
          label: I18n.get( "undo.deleted_watch" ),
          toast: true,
          undo: async () => { await Api.restoreWatch( watch.id ); await this.refresh(); },
          redo: async () => { await Api.deleteWatch( watch.id ); await this.refresh(); },
        } );
      } );
      // The whole group is data-write: with every button hidden, a menu left
      // showing would open on nothing.
      const actions = Dom.rowActions( watch.name , [ edit , test , toggle , remove ] );
      actions.setAttribute( "data-write" , "" );

      body.appendChild( Dom.el( "tr" , { children: [
        Dom.el( "td" , { class: "text-break" , text: watch.name } ),
        Dom.el( "td" , { class: "text-break" , children: [
          Dom.el( "div" , { class: "font-monospace" , text: watch.key + ( watch.prefix ? "*" : "" ) } ),
          Dom.el( "div" , { class: "small text-body-secondary" , text: this.summary( watch ) } ),
        ] } ),
        Dom.el( "td" , { children: [ watch.enabled
          ? Dom.badge( I18n.get( "alerts.status_on" ) , "success" )
          : Dom.badge( I18n.get( "alerts.status_off" ) , "secondary" ) ] } ),
        Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.when( watch.last_alert_at , I18n.get( "alerts.never" ) ) ] } ),
        Dom.el( "td" , { children: [ actions ] } ),
      ] } ) );
    } );
  },

  // ---------------------------------------------------------------------------
  // The form
  // ---------------------------------------------------------------------------

  // One box per event, with its one-line explanation under it.
  renderEvents() {
    const holder = Dom.get( "watch-on" );
    this.events.forEach( ( event ) => {
      const id = "watch-on-" + event;
      const box = Dom.el( "input" , { class: "form-check-input" , attrs: { id: id , type: "checkbox" , value: event , "aria-describedby": id + "-help" } } );
      box.addEventListener( "change" , () => {
        // Theirs from now on: what they ticked is no longer replaced.
        this.autoOn = false;
        if ( event === "quiet" && box.checked && Dom.get( "watch-quiet-minutes" ).value === "" ) Dom.get( "watch-quiet-minutes" ).value = "60";
        this.sync();
      } );
      holder.appendChild( Dom.el( "div" , { class: "form-check" , children: [
        box,
        Dom.el( "label" , { class: "form-check-label" , text: I18n.get( "alerts.on_" + event ) , attrs: { for: id } } ),
        Dom.el( "div" , { class: "form-text mt-0" , text: I18n.get( "alerts.on_" + event + "_help" ) , attrs: { id: id + "-help" } } ),
      ] } ) );
    } );
  },

  onBox( event ) {
    return Dom.get( "watch-on-" + event );
  },

  picked() {
    return this.events.filter( ( event ) => this.onBox( event ).checked && !this.onBox( event ).disabled );
  },

  setOn( events ) {
    this.events.forEach( ( event ) => { this.onBox( event ).checked = events.includes( event ); } );
  },

  // What each choice leaves open: start and stop need a condition to go by, and
  // not "only the added text"; quiet watches one key; the all/any choice and
  // the minutes are shown only where they mean something.
  sync() {
    const added = Dom.get( "watch-added-only" ).checked;
    const prefix = Dom.get( "watch-prefix" ).checked;
    const noStart = this.rows.length === 0 || added;
    const had = this.picked().length > 0;
    [ "start" , "stop" ].forEach( ( event ) => {
      this.onBox( event ).disabled = noStart;
      if ( noStart ) this.onBox( event ).checked = false;
    } );
    this.onBox( "quiet" ).disabled = prefix;
    if ( prefix ) this.onBox( "quiet" ).checked = false;
    if ( this.autoOn ) this.setOn( [ noStart ? "change" : "start" ] );
    // Switching something off must not leave nothing ticked.
    else if ( had && this.picked().length === 0 ) this.onBox( "change" ).checked = true;
    Dom.show( Dom.get( "watch-any-row" ) , this.rows.length >= 2 );
    Dom.show( Dom.get( "watch-quiet-row" ) , this.picked().includes( "quiet" ) );
  },

  addCondition( condition , focus ) {
    this.rowCount += 1;
    const initial = condition || { op: "equals" };
    const text = ( label , max ) => Dom.el( "input" , { class: "form-control" , attrs: { type: "text" , maxlength: max , autocomplete: "off" , spellcheck: "false" , autocapitalize: "off" , "aria-label": label } } );
    const field = text( I18n.get( "alerts.cond_field_label" ) , "200" );
    field.classList.add( "font-monospace" );
    field.placeholder = I18n.get( "alerts.cond_field_placeholder" );
    field.value = initial.field || "";
    const op = Dom.el( "select" , {
      class: "form-select",
      attrs: { "aria-label": I18n.get( "alerts.cond_op_label" ) },
      children: this.ops.map( ( each ) => Dom.el( "option" , { text: I18n.get( "alerts.op_" + each ) , attrs: { value: each } } ) ),
    } );
    op.value = initial.op;
    const value = text( "" , "1000" );
    value.value = initial.value || "";
    const high = text( I18n.get( "alerts.cond_high_label" ) , "1000" );
    high.placeholder = I18n.get( "alerts.cond_high_label" );
    high.value = initial.high || "";
    const notId = "watch-not-" + this.rowCount;
    const not = Dom.el( "input" , { class: "form-check-input" , attrs: { id: notId , type: "checkbox" } } );
    not.checked = Boolean( initial.not );

    const row = { field: field , op: op , value: value , high: high , not: not };
    row.valueCol = Dom.el( "div" , { class: "col-12 col-sm-6 col-lg" , children: [ value ] } );
    row.highCol = Dom.el( "div" , { class: "col-12 col-sm-6 col-lg" , children: [ high ] } );
    row.node = Dom.el( "div" , { class: "row g-2 border rounded p-2 mx-0 align-items-center" , children: [
      Dom.el( "div" , { class: "col-12 col-sm-6 col-lg" , children: [ field ] } ),
      Dom.el( "div" , { class: "col-12 col-sm-6 col-lg" , children: [ op ] } ),
      row.valueCol,
      row.highCol,
      Dom.el( "div" , { class: "col-12 col-lg-auto d-flex align-items-center gap-3" , children: [
        Dom.el( "div" , { class: "form-check mb-0" , children: [
          not,
          Dom.el( "label" , { class: "form-check-label" , text: I18n.get( "alerts.cond_not" ) , attrs: { for: notId } } ),
        ] } ),
        this.button( "alerts.remove_condition" , "danger" , () => this.removeCondition( row ) ),
      ] } ),
    ] } );
    op.addEventListener( "change" , () => this.syncRow( row ) );
    this.rows.push( row );
    Dom.get( "watch-conditions" ).appendChild( row.node );
    this.syncRow( row );
    this.sync();
    if ( focus ) field.focus();
  },

  // The value is a number for the numeric tests, so a phone offers its number
  // pad; it stays a text input, which takes a decimal comma or point as typed.
  syncRow( row ) {
    const op = row.op.value;
    const label = I18n.get( op === "between" ? "alerts.cond_low_label" : "alerts.cond_value_label" );
    Dom.show( row.valueCol , op !== "exists" );
    Dom.show( row.highCol , op === "between" );
    row.value.setAttribute( "aria-label" , label );
    row.value.placeholder = label;
    row.value.setAttribute( "inputmode" , this.numericOps.includes( op ) ? "decimal" : "text" );
    row.high.setAttribute( "inputmode" , "decimal" );
  },

  removeCondition( row ) {
    this.rows = this.rows.filter( ( other ) => other !== row );
    row.node.remove();
    this.sync();
  },

  clearConditions() {
    this.rows = [];
    Dom.clear( Dom.get( "watch-conditions" ) );
  },

  // spec holds only what it has; the rest takes the form's defaults.
  fill( spec ) {
    Dom.get( "watch-name" ).value = spec.name || "";
    Dom.get( "watch-key" ).value = spec.key || "";
    Dom.get( "watch-prefix" ).checked = Boolean( spec.prefix );
    this.clearConditions();
    ( spec.conditions || [] ).forEach( ( condition ) => this.addCondition( condition , false ) );
    Dom.get( "watch-any" ).value = spec.any ? "any" : "all";
    Dom.get( "watch-added-only" ).checked = Boolean( spec.added_only );
    this.setOn( spec.on || [] );
    Dom.get( "watch-quiet-minutes" ).value = spec.quiet_minutes ? String( spec.quiet_minutes ) : "";
    this.channels.forEach( ( channel ) => { Dom.get( "watch-" + channel ).checked = ( spec.channels || [] ).includes( channel ); } );
    Dom.get( "watch-urgency" ).value = spec.urgency || "normal";
    Dom.get( "watch-show-value" ).checked = !spec.hide_value;
    Dom.get( "watch-cooldown" ).value = spec.cooldown_minutes ? String( spec.cooldown_minutes ) : "";
    // The options that are not the usual ones stay in sight.
    Dom.get( "watch-more" ).open = Boolean( spec.added_only || spec.cooldown_minutes );
    this.showError( "" );
    this.sync();
  },

  open( heading ) {
    Dom.text( Dom.get( "watch-heading" ) , I18n.get( heading ) );
    Dom.show( Dom.get( "watch-card" ) , true );
    Dom.reveal( Dom.get( "watch-card" ) );
    Dom.get( "watch-name" ).focus( { preventScroll: true } );
  },

  openNew( preset ) {
    this.editing = null;
    this.autoOn = true;
    this.fill( preset );
    this.open( "alerts.new_heading" );
  },

  openEdit( watch ) {
    this.editing = watch;
    this.autoOn = false;
    this.fill( watch );
    this.open( "alerts.edit_heading" );
  },

  closeForm() {
    this.editing = null;
    Dom.show( Dom.get( "watch-card" ) , false );
  },

  showError( text ) {
    Dom.text( Dom.get( "watch-error" ) , text );
    Dom.show( Dom.get( "watch-error-row" ) , text !== "" );
    if ( text !== "" ) Dom.reveal( Dom.get( "watch-error-row" ) );
  },

  whole( id ) {
    return Math.max( 0 , Math.floor( Number( Dom.get( id ).value ) || 0 ) );
  },

  collect() {
    const on = this.picked();
    return this.shape( {
      name: Dom.get( "watch-name" ).value,
      key: Dom.get( "watch-key" ).value.trim(),
      prefix: Dom.get( "watch-prefix" ).checked,
      conditions: this.rows.map( ( row ) => {
        const op = row.op.value;
        // A number is wanted for these, so a stray space is not part of it.
        const numeric = this.numericOps.includes( op );
        const typed = numeric ? row.value.value.trim() : row.value.value;
        return {
          field: row.field.value.trim(),
          op: op,
          value: op === "exists" ? "" : typed,
          high: op === "between" ? row.high.value.trim() : "",
          not: row.not.checked,
        };
      } ),
      any: Dom.get( "watch-any" ).value === "any",
      added_only: Dom.get( "watch-added-only" ).checked,
      on: on,
      quiet_minutes: on.includes( "quiet" ) ? this.whole( "watch-quiet-minutes" ) : 0,
      channels: this.channels.filter( ( channel ) => Dom.get( "watch-" + channel ).checked ),
      urgency: Dom.get( "watch-urgency" ).value,
      hide_value: !Dom.get( "watch-show-value" ).checked,
      cooldown_minutes: this.whole( "watch-cooldown" ),
    } );
  },

  async onSave( event ) {
    event.preventDefault();
    this.showError( "" );
    const spec = this.collect();
    if ( spec.on.length === 0 ) {
      this.showError( I18n.get( "alerts.none_picked" ) );
      return;
    }
    const watch = this.editing;
    const previous = watch ? this.shape( watch ) : null;
    if ( watch && JSON.stringify( spec ) === JSON.stringify( previous ) ) {
      Dom.toast( I18n.get( "ui.unchanged" ) , "ok" );
      this.closeForm();
      return;
    }
    try {
      if ( watch ) await Api.setWatch( watch.id , spec , previous );
      else await Api.createWatch( spec );
    } catch ( error ) {
      // The form stays open with what was typed. A 409 means the watch is not
      // what this page showed, so the list is read again behind it.
      this.showError( Dom.worded( error ) );
      if ( error.status === 409 ) await this.refresh();
      return;
    }
    Undo.saved( Dom.get( "watch-form" ) );
    Dom.toast( this.say( "alerts.saved" , { name: spec.name } ) , "ok" );
    this.closeForm();
    try {
      await this.refresh();
    } catch ( error ) { App.showError( error.message ); }
    if ( !watch ) return;
    // Each direction says what it expects to find, so a change made somewhere
    // else in the meantime is refused rather than overwritten.
    Undo.record( {
      label: I18n.get( "undo.edit_watch" ),
      toast: true,
      undo: async () => { await Api.setWatch( watch.id , previous , spec ); await this.refresh(); },
      redo: async () => { await Api.setWatch( watch.id , spec , previous ); await this.refresh(); },
    } );
  },

  // ---------------------------------------------------------------------------
  // Recent alerts
  // ---------------------------------------------------------------------------

  statusBadge( alert ) {
    const tones = { sent: "success" , pending: "warning" , failed: "danger" , skipped: "secondary" };
    return Dom.badge( I18n.get( "alerts.result_" + alert.status ) || alert.status , tones[ alert.status ] || "secondary" );
  },

  async refreshAlerts() {
    const body = Dom.get( "alerts-table" ).querySelector( "tbody" );
    await Pager.load( "alerts-table" , "alerts" , ( offset ) => Api.alerts( offset ) , ( alert ) => {
      body.appendChild( Dom.el( "tr" , { children: [
        Dom.el( "td" , { class: "text-nowrap" , children: [ Dom.when( alert.created_at ) ] } ),
        Dom.el( "td" , { class: "text-break" , text: alert.title } ),
        Dom.el( "td" , { class: "text-break font-monospace" , text: alert.key || "" } ),
        Dom.el( "td" , { text: I18n.get( "alerts.event_" + alert.event ) || alert.event } ),
        Dom.el( "td" , { text: I18n.get( "alerts.channel_" + alert.channel ) || alert.channel || "" } ),
        Dom.el( "td" , { children: [
          this.statusBadge( alert ),
          Dom.el( "div" , { class: "small text-body-secondary text-break" , text: alert.last_error || "" } ),
        ] } ),
      ] } ) );
    } );
  },

  // ---------------------------------------------------------------------------
  // Where alerts go
  // ---------------------------------------------------------------------------

  // The saved/not set mark and Remove button beside a field that is never
  // filled in again. field: { name , flag , label , help , secret , remove }.
  buildFields( holderId , fields , onRemove ) {
    const holder = Dom.get( holderId );
    return fields.map( ( field ) => {
      const id = holderId + "-" + field.name.replace( /_/g , "-" );
      const input = Dom.el( "input" , { class: "form-control" , attrs: {
        id: id,
        type: field.secret ? "password" : "text",
        autocomplete: "off",
        spellcheck: "false",
        autocapitalize: "off",
        maxlength: field.max || "200",
      } } );
      if ( field.placeholder ) input.placeholder = I18n.get( field.placeholder );
      const state = Dom.el( "span" , { class: "badge" } );
      const entry = { name: field.name , flag: field.flag , input: input , state: state , remove: null };
      entry.remove = this.button( field.remove || "alerts.remove_button" , "danger" , () => onRemove( entry ) );
      const help = field.help ? I18n.get( field.help ) : "";
      if ( help !== "" ) input.setAttribute( "aria-describedby" , id + "-help" );
      const children = [
        Dom.el( "div" , { class: "d-flex align-items-center justify-content-between gap-2 mb-1" , children: [
          Dom.el( "label" , { class: "form-label mb-0" , text: I18n.get( field.label ) , attrs: { for: id } } ),
          state,
        ] } ),
        Dom.el( "div" , { class: "input-group" , children: [ input , entry.remove ] } ),
      ];
      if ( help !== "" ) children.push( Dom.el( "div" , { class: "form-text" , text: help , attrs: { id: id + "-help" } } ) );
      holder.appendChild( Dom.el( "div" , { class: "col-md-6" , children: children } ) );
      return entry;
    } );
  },

  // The mark and the Remove button follow what the server says is saved; what
  // was typed is left alone.
  paintFields( fields , saved ) {
    fields.forEach( ( field ) => {
      const set = Boolean( saved[ field.flag ] );
      Dom.text( field.state , I18n.get( set ? "alerts.state_saved" : "alerts.state_unset" ) );
      field.state.className = "badge text-bg-" + ( set ? "success" : "secondary" );
      Dom.show( field.remove , set );
    } );
  },

  initKeys() {
    const fields = [
      { name: "pushover_user" , flag: "pushover_user_set" , label: "alerts.pushover_user_label" , secret: true },
      { name: "pushover_token" , flag: "pushover_token_set" , label: "alerts.pushover_token_label" , help: "alerts.pushover_token_help" , secret: true },
      { name: "ipb_user" , flag: "ipb_user_set" , label: "alerts.ipb_user_label" , secret: true },
      { name: "ipb_token" , flag: "ipb_token_set" , label: "alerts.ipb_token_label" , help: "alerts.ipb_token_help" , secret: true },
    ];
    this.keyFields = this.buildFields( "alert-keys" , fields , ( field ) => this.removeKey( field ) );
    Dom.onSubmit( Dom.get( "alert-keys-form" ) , this.onSaveKeys.bind( this ) );
    [ "pushover" , "ipb" ].forEach( ( channel ) => {
      Dom.onPress( Dom.get( "alert-test-" + channel ) , async () => {
        try {
          await Api.testAlert( channel );
          Dom.toast( I18n.get( "alerts.key_test_sent" ) , "ok" );
          await this.refreshAlerts();
        } catch ( error ) { App.showError( error.message ); }
      } );
    } );
    this.loadKeys();
  },

  async loadKeys() {
    try {
      const saved = await Api.alertSettings();
      this.paintFields( this.keyFields , saved );
      this.showNotes( saved );
    } catch ( error ) { App.showError( error.message ); }
  },

  // What stops an alert from arriving, said plainly where the keys are set.
  showNotes( saved ) {
    const notes = [];
    if ( !saved.pushover_on ) notes.push( "alerts.note_pushover_off" );
    else if ( !saved.server_pushover_token && !saved.pushover_token_set ) notes.push( "alerts.note_pushover_token" );
    if ( !saved.server_ipb ) notes.push( "alerts.note_no_ipb" );
    else if ( !saved.server_ipb_token && !saved.ipb_token_set ) notes.push( "alerts.note_ipb_token" );
    const list = Dom.get( "alert-notes" );
    list.replaceChildren( ...notes.map( ( key ) => Dom.el( "li" , { text: I18n.get( key ) } ) ) );
    Dom.show( list , notes.length > 0 );
  },

  // Only what was filled in is sent: a field left out keeps what is saved.
  async onSaveKeys( event ) {
    event.preventDefault();
    const body = {};
    this.keyFields.forEach( ( field ) => {
      const value = field.input.value.trim();
      if ( value !== "" ) body[ field.name ] = value;
    } );
    if ( Object.keys( body ).length === 0 ) {
      Dom.toast( I18n.get( "ui.unchanged" ) , "ok" );
      return;
    }
    try {
      await Api.setAlertSettings( body );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    this.keyFields.forEach( ( field ) => { field.input.value = ""; } );
    Dom.toast( I18n.get( "alerts.keys_saved" ) , "ok" );
    await this.loadKeys();
  },

  async removeKey( field ) {
    if ( !( await Dom.confirm( I18n.get( "alerts.remove_confirm" ) ) ) ) return;
    try {
      await Api.setAlertSettings( { [ field.name ]: "" } );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    field.input.value = "";
    Dom.toast( I18n.get( "alerts.removed" ) , "ok" );
    await this.loadKeys();
  },

  // The owner's card: what every account's alerts are sent with.
  async initServer() {
    const fields = [
      { name: "pushover_token" , flag: "pushover_token_set" , label: "alerts.server_pushover_token_label" , help: "alerts.server_pushover_token_help" , secret: true },
      { name: "ipb_url" , flag: "ipb_url_set" , label: "alerts.server_ipb_url_label" , help: "alerts.server_ipb_url_help" , placeholder: "alerts.server_ipb_url_placeholder" , max: "500" , remove: "alerts.disconnect_button" },
      { name: "ipb_token" , flag: "ipb_token_set" , label: "alerts.server_ipb_token_label" , secret: true },
    ];
    this.serverFields = this.buildFields( "alert-server" , fields , ( field ) => this.removeServerKey( field ) );
    Dom.onSubmit( Dom.get( "alert-server-form" ) , this.onSaveServer.bind( this ) );
    Dom.show( Dom.get( "alert-server-card" ) , true );
    await this.loadServer();
  },

  async loadServer() {
    try {
      const saved = await Api.serverAlertSettings();
      this.loadedUrl = saved.ipb_url;
      // The address is not a secret, so it is shown; the tokens never are.
      const url = this.serverFields.find( ( field ) => field.name === "ipb_url" );
      url.input.value = saved.ipb_url;
      this.paintFields( this.serverFields , { ...saved , ipb_url_set: saved.ipb_url !== "" } );
    } catch ( error ) { App.showError( error.message ); }
  },

  async onSaveServer( event ) {
    event.preventDefault();
    const body = {};
    this.serverFields.forEach( ( field ) => {
      const value = field.input.value.trim();
      if ( field.name === "ipb_url" ) {
        if ( value !== this.loadedUrl ) body.ipb_url = value;
      } else if ( value !== "" ) body[ field.name ] = value;
    } );
    if ( Object.keys( body ).length === 0 ) {
      Dom.toast( I18n.get( "ui.unchanged" ) , "ok" );
      return;
    }
    try {
      await Api.setServerAlertSettings( body );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    this.serverFields.forEach( ( field ) => { if ( field.name !== "ipb_url" ) field.input.value = ""; } );
    Dom.toast( I18n.get( "alerts.server_saved" ) , "ok" );
    await this.loadServer();
    await this.loadKeys();
  },

  async removeServerKey( field ) {
    if ( !( await Dom.confirm( I18n.get( "alerts.remove_confirm" ) ) ) ) return;
    try {
      await Api.setServerAlertSettings( { [ field.name ]: "" } );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    field.input.value = "";
    Dom.toast( I18n.get( "alerts.removed" ) , "ok" );
    await this.loadServer();
    await this.loadKeys();
  },
};
