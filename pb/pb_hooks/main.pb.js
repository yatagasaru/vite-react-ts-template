onBootstrap(e => {
  e.next();

  require(`${__hooks}/utils/env.js`);
});
